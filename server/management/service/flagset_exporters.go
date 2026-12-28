package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
)

const (
	maxExporters       = 20
	maxExporterTextLen = 2048
)

var (
	exporterEventTypes = []string{"feature", "tracking"}
	exporterFormats    = []string{"json", "csv", "parquet"}
	// The names parquet-go's CompressionCodecFromString accepts.
	exporterParquetCodecs = []string{"UNCOMPRESSED", "SNAPPY", "GZIP", "LZO", "BROTLI", "LZ4", "ZSTD", "LZ4_RAW"}
	// The kinds whose exporter IsBulk in go-feature-flag: the relay proxy buffers
	// their events and flushes on flushInterval or maxEventInMemory. The others
	// send each event at once and ignore both.
	bulkExporters = []model.ExporterKind{
		model.ExporterFile, model.ExporterS3, model.ExporterGoogleStorage, model.ExporterAzureBlobStorage,
		model.ExporterWebhook, model.ExporterBigQuery,
	}
)

// ListExporters returns the exporters of the flagset, secrets included.
func (s *FlagsetService) ListExporters(ctx context.Context, id string) ([]model.Exporter, error) {
	return s.repo.GetExporters(ctx, id)
}

// ReplaceExporters validates and stores the whole exporter list of the
// flagset. The audit entry records names, kinds and states only: the other
// fields can be credentials.
func (s *FlagsetService) ReplaceExporters(
	ctx context.Context, actor model.Actor, id string, es []model.Exporter,
) ([]model.Exporter, error) {
	if es == nil {
		es = []model.Exporter{}
	}
	if err := validateExporters(es); err != nil {
		return nil, err
	}
	return replaceFlagsetList(ctx, s, actor, id, es, s.repo.GetExporters, s.repo.UpdateExporters, exportersAudit)
}

func exportersAudit(es []model.Exporter) map[string]any {
	out := make([]map[string]any, len(es))
	for i, e := range es {
		out[i] = map[string]any{"name": e.Name, "kind": e.Kind, "enabled": e.Enabled}
	}
	return map[string]any{"exporters": out}
}

// validateExporters returns every problem at once and normalizes es in place:
// text is trimmed and fields the kind does not use are dropped. The kinds and
// their required fields follow ExporterConf.IsValid in go-feature-flag's
// cmd/relayproxy/config/exporter.go. Studio is stricter where the relay proxy
// takes anything: eventType and format must be known values (there, a typo
// silently means the default), URLs must be absolute http(s) URLs,
// googleCredentials must be a Google service account key (see credentials:
// other credential types let a team admin make the relay proxy read its own
// files), the numbers cannot be negative, and an opentelemetry exporter cannot
// take tracking events, which it would drop.
func validateExporters(es []model.Exporter) error {
	var errs model.ValidationErrors
	if len(es) > maxExporters {
		errs = append(errs, model.ValidationError{
			Field: "exporters", Message: fmt.Sprintf("exporters must have at most %d items", maxExporters),
		})
	}
	for i := range es {
		errs = append(errs, validateExporter(&es[i], fmt.Sprintf("exporters[%d].", i))...)
	}
	return errs.Err()
}

func validateExporter(e *model.Exporter, p string) model.ValidationErrors {
	// Start from an exporter holding the fields of every kind only: each kind
	// then copies its own from in, so the others never reach the database.
	in := *e
	*e = model.Exporter{Name: in.Name, Kind: in.Kind, Enabled: in.Enabled}
	c := exporterCheck{prefix: p}
	c.errs = validateName(&e.Name, p+"name")
	c.enum(&e.EventType, strings.ToLower(in.EventType), "eventType", exporterEventTypes)
	if slices.Contains(bulkExporters, e.Kind) {
		e.FlushInterval, e.MaxEventInMemory = in.FlushInterval, in.MaxEventInMemory
		c.notNegative(e.FlushInterval, "flushInterval")
		c.notNegative(e.MaxEventInMemory, "maxEventInMemory")
	}
	c.kindFields(e, &in)
	return c.errs
}

// exporterCheck collects the problems of one exporter; prefix names it in
// the fields ("exporters[0].").
type exporterCheck struct {
	prefix string
	errs   model.ValidationErrors
}

// kindFields copies into e the fields of in that its kind uses, checked.
func (c *exporterCheck) kindFields(e, in *model.Exporter) {
	p := c.prefix
	switch e.Kind {
	case model.ExporterFile:
		c.text(&e.OutputDir, in.OutputDir, "outputDir", true)
		c.fileOptions(e, in)
	case model.ExporterS3, model.ExporterGoogleStorage:
		c.text(&e.Bucket, in.Bucket, "bucket", true)
		c.text(&e.Path, in.Path, "path", false)
		c.fileOptions(e, in)
	case model.ExporterAzureBlobStorage:
		c.text(&e.Container, in.Container, "container", true)
		c.text(&e.AccountName, in.AccountName, "accountName", true)
		c.text(&e.AccountKey, in.AccountKey, "accountKey", false)
		c.text(&e.Path, in.Path, "path", false)
		c.fileOptions(e, in)
	case model.ExporterWebhook:
		e.EndpointURL, e.Secret, e.Headers, e.Meta = in.EndpointURL, in.Secret, in.Headers, in.Meta
		c.add(validateHTTPURL(&e.EndpointURL, p+"endpointUrl"))
		c.add(validateHeaders(e.Headers, p+"headers"))
		c.meta(e.Meta)
	case model.ExporterLog:
		c.text(&e.LogFormat, in.LogFormat, "logFormat", false)
	case model.ExporterKinesis:
		c.text(&e.StreamArn, in.StreamArn, "streamArn", false)
		c.text(&e.StreamName, in.StreamName, "streamName", false)
		if e.StreamArn == "" && e.StreamName == "" {
			c.fail("streamName", "is required when streamArn is empty")
		}
	case model.ExporterSQS:
		e.QueueURL = in.QueueURL
		c.add(validateHTTPURL(&e.QueueURL, p+"queueUrl"))
	case model.ExporterKafka:
		c.text(&e.Topic, in.Topic, "topic", true)
		c.addresses(e, in.Addresses)
	case model.ExporterPubSub:
		c.text(&e.ProjectID, in.ProjectID, "projectId", true)
		c.text(&e.Topic, in.Topic, "topic", true)
	case model.ExporterBigQuery:
		c.text(&e.ProjectID, in.ProjectID, "projectId", true)
		c.text(&e.DatasetID, in.DatasetID, "datasetId", true)
		c.text(&e.TableName, in.TableName, "tableName", false)
		c.credentials(e, in.GoogleCredentials)
		e.AutoMigrate = in.AutoMigrate
	case model.ExporterOpenTelemetry:
		c.text(&e.TracerName, in.TracerName, "tracerName", false)
		// The relay proxy accepts it but its exporter drops every event that is
		// not a flag evaluation, so it would export nothing.
		if e.EventType == "tracking" {
			c.fail("eventType", "must be feature for kind opentelemetry: it only exports flag evaluations")
		}
	default:
		c.fail("kind", "must be one of file, s3, googleStorage, azureBlobStorage, webhook, log, kinesis, sqs, "+
			"kafka, pubsub, bigquery, opentelemetry")
	}
}

func (c *exporterCheck) add(errs model.ValidationErrors) { c.errs = append(c.errs, errs...) }

func (c *exporterCheck) fail(name, problem string) {
	field := c.prefix + name
	c.errs = append(c.errs, model.ValidationError{Field: field, Message: field + " " + problem})
}

// text sets *dst to the trimmed src, a free-form value sent to the relay
// proxy.
func (c *exporterCheck) text(dst *string, src, name string, required bool) {
	*dst = src
	c.add(validateConfigText(dst, c.prefix+name, maxExporterTextLen))
	if required && *dst == "" {
		c.fail(name, "is required")
	}
}

// enum sets *dst to src, which must be empty (the relay proxy's default) or
// one of allowed.
func (c *exporterCheck) enum(dst *string, src, name string, allowed []string) {
	*dst = strings.TrimSpace(src)
	if *dst != "" && !slices.Contains(allowed, *dst) {
		c.fail(name, "must be one of "+strings.Join(allowed, ", "))
	}
}

func (c *exporterCheck) notNegative(v int64, name string) {
	if v < 0 {
		c.fail(name, "must not be negative")
	}
}

// fileOptions are shared by the kinds that write files. The relay proxy
// lowercases the format itself and matches the codec in upper case.
func (c *exporterCheck) fileOptions(e, in *model.Exporter) {
	c.enum(&e.Format, strings.ToLower(in.Format), "format", exporterFormats)
	c.text(&e.Filename, in.Filename, "filename", false)
	c.enum(&e.ParquetCompressionCodec, strings.ToUpper(in.ParquetCompressionCodec),
		"parquetCompressionCodec", exporterParquetCodecs)
	// The relay proxy writes each rendered line as is, so the template is not
	// trimmed and keeps its line breaks and tabs.
	e.CsvTemplate = in.CsvTemplate
	printable := strings.NewReplacer("\n", "", "\r", "", "\t", "").Replace(in.CsvTemplate)
	c.add(validateConfigText(&printable, c.prefix+"csvTemplate", maxExporterTextLen))
}

func (c *exporterCheck) meta(meta map[string]string) {
	for k, v := range meta {
		if k == "" || strings.ContainsFunc(k+v, unicode.IsControl) {
			c.fail("meta", fmt.Sprintf("entry %q must have a key and no control characters", k))
		}
	}
}

func (c *exporterCheck) addresses(e *model.Exporter, addresses []string) {
	e.Addresses = addresses
	if len(addresses) == 0 {
		c.fail("addresses", "is required")
	}
	for i := range e.Addresses {
		c.text(&e.Addresses[i], e.Addresses[i], "addresses", true)
	}
}

// The token endpoint and universe of a service account key downloaded from
// Google Cloud: the only ones a stored key may name (see credentials).
const (
	googleOAuthURL       = "https://oauth2.googleapis.com/token"
	googleUniverseDomain = "googleapis.com"
)

// credentials accepts a BigQuery exporter's googleCredentials only when it is
// a Google service account key, and stores it on one line.
//
// The relay proxy hands this document to Google's client library as is, and
// accepts every credential type the library knows (go-feature-flag
// exporter/bigqueryexporter, credentialsType). Most of those types are not
// keys but instructions on where to get a token, followed on the relay proxy's
// host:
//   - external_account (workload identity federation) reads a token from a
//     file, a URL or a command named in credential_source, and posts it to
//     token_url. Any team admin could make the company's relay proxy read one
//     of its own files (its Kubernetes token, the goff-proxy.yaml holding the
//     Studio secret) and send it to a server of their choice, or call any URL
//     its network reaches.
//   - impersonated_service_account and authorized_user also send tokens to
//     URLs taken from the document.
//
// A service account key only holds a private key, so it is the one type
// accepted. Two of its fields still choose where requests go, so they must be
// left out or hold Google's values: token_uri, where the library sends its
// signed token request, and universe_domain, which moves every Google API
// call (the exported events included) to another domain.
//
// The document is read with encoding/json, as the relay proxy and Google's
// library read it, so all three agree on its type even when a key is repeated
// or differs in case. Studio is stricter than the relay proxy here: workload
// identity, impersonation and user credentials stay available by leaving
// googleCredentials empty, so the relay proxy uses the Google identity of its
// own environment, which its operator controls.
func (c *exporterCheck) credentials(e *model.Exporter, raw string) {
	if raw = strings.TrimSpace(raw); raw == "" {
		return
	}
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(raw)); err != nil {
		c.fail("googleCredentials", "must be a JSON document")
		return
	}
	var key struct {
		Type           string `json:"type"`
		TokenURI       string `json:"token_uri"`
		UniverseDomain string `json:"universe_domain"`
	}
	if json.Unmarshal(b.Bytes(), &key) != nil || key.Type != "service_account" {
		c.fail("googleCredentials", `must be a service account key, with "type": "service_account"`)
		return
	}
	if key.TokenURI != "" && key.TokenURI != googleOAuthURL {
		c.fail("googleCredentials", "token_uri must be "+googleOAuthURL+" or left out")
	}
	if key.UniverseDomain != "" && key.UniverseDomain != googleUniverseDomain {
		c.fail("googleCredentials", "universe_domain must be "+googleUniverseDomain+" or left out")
	}
	e.GoogleCredentials = b.String()
}
