package model

import (
	"encoding/json"
	"time"
)

// RelayProxySecret authenticates the relay proxies of a company to Studio
// ("Authorization: Bearer <secret>"), so they can read its flagsets and flags.
type RelayProxySecret struct {
	Secret    string    `json:"secret" example:"goff_rp_4f9c…"`
	CreatedAt time.Time `json:"createdAt"`
	// PreviousExpiresAt is when the secret the last rotation replaced stops
	// being accepted; absent when there is none or it expired. That secret
	// itself is never returned.
	PreviousExpiresAt *time.Time `json:"previousExpiresAt,omitempty"`
	// PreviousSecretEnd is the last 5 characters of that secret, so admins
	// can tell which relay proxies still use it; set with PreviousExpiresAt.
	PreviousSecretEnd *string `json:"previousSecretEnd,omitempty" example:"9c2b7"`
}

// MaxRelayProxyPreviousSecretSeconds caps how long a rotated secret stays
// valid: 30 days.
const MaxRelayProxyPreviousSecretSeconds = 30 * 24 * 60 * 60

// RotateRelayProxySecretRequest is the optional body of a rotation.
type RotateRelayProxySecretRequest struct {
	// KeepPreviousSeconds keeps the current secret valid this long next to the
	// new one; 0 (the default) revokes it at once.
	KeepPreviousSeconds int `json:"keepPreviousSeconds" minimum:"0" maximum:"2592000" example:"86400"`
}

// RelayProxyFile is the document a relay proxy loads with its studio.url
// option: only flagSets is read, the rest stays in its goff-proxy.yaml.
type RelayProxyFile struct {
	FlagSets []RelayProxyFlagSet `json:"flagSets"`
}

// RelayProxyFlagSet is a flagSets[] entry of the relay proxy configuration,
// with the relay proxy's field names.
type RelayProxyFlagSet struct {
	Name       string                `json:"name"`
	APIKeys    []string              `json:"apiKeys"`
	FileFormat string                `json:"fileFormat"`
	Retrievers []RelayProxyRetriever `json:"retrievers"`
	Notifiers  []RelayProxyNotifier  `json:"notifiers,omitempty"`
	Exporters  []RelayProxyExporter  `json:"exporters,omitempty"`
	// EvaluationContextEnrichment is a JSON object, or absent when unset.
	EvaluationContextEnrichment json.RawMessage `json:"evaluationContextEnrichment,omitempty" swaggertype:"object"` //nolint:lll // struct tags cannot be wrapped
	RelayProxySettings
}

// RelayProxyRetriever is an http retriever reading a flagset's flags back
// from Studio.
type RelayProxyRetriever struct {
	Kind    string              `json:"kind" example:"http"`
	URL     string              `json:"url"`
	Headers map[string][]string `json:"headers"`
}

// RelayProxyNotifier is a notifier in the relay proxy's shape: unlike
// Notifier, its headers hold a list of values.
type RelayProxyNotifier struct {
	Kind        NotifierKind        `json:"kind"`
	WebhookURL  string              `json:"webhookUrl,omitempty"`
	EndpointURL string              `json:"endpointUrl,omitempty"`
	Secret      string              `json:"secret,omitempty"`
	Headers     map[string][]string `json:"headers,omitempty"`
}

// RelayProxyExporter is an exporter under the relay proxy's ExporterConf names
// (go-feature-flag cmd/relayproxy/config/exporter.go): unlike Exporter, its
// headers hold a list of values and kafka settings are nested.
type RelayProxyExporter struct {
	Kind                    ExporterKind         `json:"kind"`
	EventType               string               `json:"eventType,omitempty"`
	FlushInterval           int64                `json:"flushInterval,omitempty"`
	MaxEventInMemory        int64                `json:"maxEventInMemory,omitempty"`
	OutputDir               string               `json:"outputDir,omitempty"`
	Format                  string               `json:"format,omitempty"`
	Filename                string               `json:"filename,omitempty"`
	CsvTemplate             string               `json:"csvTemplate,omitempty"`
	ParquetCompressionCodec string               `json:"parquetCompressionCodec,omitempty"`
	Bucket                  string               `json:"bucket,omitempty"`
	Path                    string               `json:"path,omitempty"`
	Container               string               `json:"container,omitempty"`
	AccountName             string               `json:"accountName,omitempty"`
	AccountKey              string               `json:"accountKey,omitempty"`
	EndpointURL             string               `json:"endpointUrl,omitempty"`
	Secret                  string               `json:"secret,omitempty"`
	Headers                 map[string][]string  `json:"headers,omitempty"`
	Meta                    map[string]string    `json:"meta,omitempty"`
	QueueURL                string               `json:"queueUrl,omitempty"`
	LogFormat               string               `json:"logFormat,omitempty"`
	StreamArn               string               `json:"streamArn,omitempty"`
	StreamName              string               `json:"streamName,omitempty"`
	Topic                   string               `json:"topic,omitempty"`
	Kafka                   *RelayProxyKafkaConf `json:"kafka,omitempty"`
	ProjectID               string               `json:"projectID,omitempty"`
	DatasetID               string               `json:"datasetID,omitempty"`
	TableName               string               `json:"tableName,omitempty"`
	GoogleCredentials       string               `json:"googleCredentials,omitempty"`
	AutoMigrate             bool                 `json:"autoMigrate,omitempty"`
	TracerName              string               `json:"tracerName,omitempty"`
}

// RelayProxyKafkaConf is the kafka block of a kafka exporter.
type RelayProxyKafkaConf struct {
	Topic     string   `json:"topic"`
	Addresses []string `json:"addresses"`
}
