package service

import (
	"context"
	_ "embed"
	"encoding/json"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"unicode"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
)

//go:embed templates/goff-proxy.yaml.tmpl
var relayProxyTemplateText string

// The DB URI reuses Studio's host and database but never its credentials: the
// relay proxy gets its own role that only needs SELECT on goff_flags. A flagset without a key
// is commented out because the relay proxy rejects a flagset with no apiKeys,
// and an empty flagSets list would make it fall back to top-level retrievers.
var relayProxyTemplate = template.Must(template.New("goff-proxy.yaml").Funcs(template.FuncMap{
	"quote":      strconv.Quote,
	"comment":    yamlComment,
	"enrichment": yamlEnrichment,
	"options":    exporterOptions,
}).Parse(relayProxyTemplateText))

type yamlOption struct{ Key, Value string }

// exporterOptions lists the options an exporter sets, under their relay proxy
// names and ready to be written. Its kafka settings, headers and meta are
// nested, so the template writes them.
func exporterOptions(e model.Exporter) []yamlOption {
	var opts []yamlOption
	text := func(key, value string) {
		if value != "" {
			opts = append(opts, yamlOption{key, strconv.Quote(value)})
		}
	}
	number := func(key string, value int64) {
		if value != 0 {
			opts = append(opts, yamlOption{key, strconv.FormatInt(value, 10)})
		}
	}
	text("eventType", e.EventType)
	number("flushInterval", e.FlushInterval)
	number("maxEventInMemory", e.MaxEventInMemory)
	text("outputDir", e.OutputDir)
	text("bucket", e.Bucket)
	text("container", e.Container)
	text("accountName", e.AccountName)
	text("accountKey", e.AccountKey)
	text("path", e.Path)
	text("format", e.Format)
	text("filename", e.Filename)
	text("csvTemplate", e.CsvTemplate)
	text("parquetCompressionCodec", e.ParquetCompressionCodec)
	text("endpointUrl", e.EndpointURL)
	text("secret", e.Secret)
	text("queueUrl", e.QueueURL)
	text("logFormat", e.LogFormat)
	text("streamArn", e.StreamArn)
	text("streamName", e.StreamName)
	text("projectID", e.ProjectID)
	text("datasetID", e.DatasetID)
	text("tableName", e.TableName)
	text("googleCredentials", e.GoogleCredentials)
	if e.AutoMigrate {
		opts = append(opts, yamlOption{"autoMigrate", "true"})
	}
	text("tracerName", e.TracerName)
	if e.Kind != model.ExporterKafka {
		text("topic", e.Topic)
	}
	return opts
}

// yamlEnrichment renders the enrichment object as a one-line JSON (hence YAML
// flow) mapping, or "" when unset, null or empty so the key is left out.
// Re-marshaling compacts the jsonb text so it stays on its line.
func yamlEnrichment(raw json.RawMessage) string {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil || len(m) == 0 {
		return ""
	}
	b, _ := json.Marshal(m) // decoded from JSON, so it always re-encodes
	return string(b)
}

// yamlComment keeps a free-form name on its comment line: YAML also breaks lines
// on U+0085/U+2028/U+2029 and rejects control characters, so every
// non-printable rune becomes a space (strings.Map turns invalid UTF-8 into U+FFFD).
func yamlComment(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, s)
}

// RelayProxyConfig renders the goff-proxy.yaml serving every live flagset of
// the company.
func (s *FlagsetService) RelayProxyConfig(ctx context.Context, companyID string) (string, error) {
	flagsets, err := s.repo.ListForRelayProxy(ctx, companyID)
	if err != nil {
		return "", err
	}
	return renderRelayProxyConfig(flagsets, relayProxyDBURI(s.repo.DBTarget()))
}

// relayProxyDBURI is the URI the relay proxy should use, as seen from Studio:
// the host may differ from the relay proxy's network, hence the UI tip. A unix
// socket host has no URL form, so it stays a placeholder.
func relayProxyDBURI(host string, port uint16, database string) string {
	if host == "" || strings.HasPrefix(host, "/") {
		host = "<host>"
	}
	database = url.PathEscape(database)
	if database == "" {
		database = "<db>"
	}
	return "postgres://goff_relay:<password>@" + net.JoinHostPort(host, strconv.Itoa(int(port))) + "/" + database
}

func renderRelayProxyConfig(flagsets []model.RelayProxyFlagset, dbURI string) (string, error) {
	served := false
	for i, fs := range flagsets {
		served = served || len(fs.APIKeys) > 0
		flagsets[i].Notifiers = slices.DeleteFunc(slices.Clone(fs.Notifiers), func(n model.Notifier) bool {
			return !n.Enabled
		})
		flagsets[i].Exporters = slices.DeleteFunc(slices.Clone(fs.Exporters), func(e model.Exporter) bool {
			return !e.Enabled
		})
	}
	var b strings.Builder
	err := relayProxyTemplate.Execute(&b, struct {
		Flagsets []model.RelayProxyFlagset
		Served   bool
		URI      string
	}{flagsets, served, dbURI})
	return b.String(), err
}
