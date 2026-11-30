package model

import (
	"encoding/json"
	"time"
)

// Flagset groups flags served to relay proxies through its API keys. Relay
// proxies load it from Studio with its flags, notifiers, exporters and
// RelayProxySettings (see RelayProxyFlagSet).
type Flagset struct {
	ID          string `db:"id" json:"id"`
	TeamID      string `db:"team_id" json:"teamId"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
	// APIKeyCount, FlagCount and EnabledFlagCount are computed by the query;
	// their db tags name the SELECT aliases.
	APIKeyCount      int `db:"api_key_count" json:"apiKeyCount"`
	FlagCount        int `db:"flag_count" json:"flagCount"`
	EnabledFlagCount int `db:"enabled_flag_count" json:"enabledFlagCount"`
	// EvaluationContextEnrichment is a free-form object merged into every
	// evaluation context for flags in this flagset (enrichment value wins on
	// key collision).
	EvaluationContextEnrichment json.RawMessage `db:"evaluation_context_enrichment" json:"evaluationContextEnrichment,omitempty" swaggertype:"object"` //nolint:lll // struct tags cannot be wrapped
	// DefaultTestingEvaluationContext is the evaluation context proposed by
	// default in the UI's flag test/evaluate panel for flags in this flagset.
	DefaultTestingEvaluationContext json.RawMessage `db:"default_testing_evaluation_context" json:"defaultTestingEvaluationContext,omitempty" swaggertype:"object"` //nolint:lll // struct tags cannot be wrapped
	RelayProxySettings
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// RelayProxySettings are the flagset's options in the relay proxy configuration
// (its flagSets[] entry, same names); the defaults are the relay proxy's.
type RelayProxySettings struct {
	// PollingInterval is how often, in milliseconds, the relay proxy reloads
	// the flagset's flags.
	PollingInterval         int    `db:"polling_interval" json:"pollingInterval" example:"60000"`
	StartWithRetrieverError bool   `db:"start_with_retriever_error" json:"startWithRetrieverError"`
	EnablePollingJitter     bool   `db:"enable_polling_jitter" json:"enablePollingJitter"`
	DisableNotifierOnInit   bool   `db:"disable_notifier_on_init" json:"disableNotifierOnInit"`
	Environment             string `db:"environment" json:"environment" example:"production"`
}

type CreateFlagsetRequest struct {
	Name                            string          `json:"name" validate:"required" example:"production"`
	Description                     string          `json:"description"`
	EvaluationContextEnrichment     json.RawMessage `json:"evaluationContextEnrichment,omitempty" swaggertype:"object"`
	DefaultTestingEvaluationContext json.RawMessage `json:"defaultTestingEvaluationContext,omitempty" swaggertype:"object"`
}

// UpdateFlagsetRequest is a partial update: absent fields are left unchanged,
// and null clears a JSON setting.
type UpdateFlagsetRequest struct {
	Name                            *string         `json:"name,omitempty"`
	Description                     *string         `json:"description,omitempty"`
	EvaluationContextEnrichment     json.RawMessage `json:"evaluationContextEnrichment,omitempty" swaggertype:"object"`
	DefaultTestingEvaluationContext json.RawMessage `json:"defaultTestingEvaluationContext,omitempty" swaggertype:"object"`
	// PollingInterval is in milliseconds, between MinPollingInterval and
	// MaxPollingInterval.
	PollingInterval         *int    `json:"pollingInterval,omitempty" example:"60000"`
	StartWithRetrieverError *bool   `json:"startWithRetrieverError,omitempty"`
	EnablePollingJitter     *bool   `json:"enablePollingJitter,omitempty"`
	DisableNotifierOnInit   *bool   `json:"disableNotifierOnInit,omitempty"`
	Environment             *string `json:"environment,omitempty" example:"production"`
}

// The relay proxy accepts any interval from 1s, and a negative one to disable
// polling. Studio is stricter: polling is how flag edits reach the relay
// proxy, so it can't be disabled, and a day caps the wait for an edit.
const (
	MinPollingInterval = 1000
	MaxPollingInterval = 24 * 60 * 60 * 1000
)

type FlagsetAPIKey struct {
	ID        string  `db:"id" json:"id"`
	FlagsetID string  `db:"flagset_id" json:"flagsetId"`
	Label     string  `db:"label" json:"label"`
	APIKey    string  `db:"api_key" json:"apiKey"`
	CreatedBy *string `db:"created_by" json:"createdBy,omitempty"`
	// CreatedByName is joined from users; nil once the creator is deleted.
	CreatedByName *string   `db:"created_by_name" json:"createdByName,omitempty"`
	CreatedAt     time.Time `db:"created_at" json:"createdAt"`
}

type CreateAPIKeyRequest struct {
	Label string `json:"label" validate:"required" example:"relay-proxy-prod"`
}

// RelayProxyFlagset is a live flagset with its API keys, notifiers and
// exporters, as needed to write a relay proxy configuration.
type RelayProxyFlagset struct {
	ID      string   `db:"id" json:"id"`
	Name    string   `db:"name" json:"name"`
	APIKeys []string `db:"api_keys" json:"apiKeys"`
	// EvaluationContextEnrichment is a JSON object, or empty when unset.
	EvaluationContextEnrichment json.RawMessage `db:"evaluation_context_enrichment" json:"evaluationContextEnrichment,omitempty"` //nolint:lll // struct tags cannot be wrapped
	Notifiers                   []Notifier      `db:"notifiers" json:"notifiers"`
	Exporters                   []Exporter      `db:"exporters" json:"exporters"`
	RelayProxySettings
}

// NotifierKind values are the relay proxy's notifier kinds. Its "log" notifier
// is not offered: the relay proxy config does not accept it per flagset.
type NotifierKind string

const (
	NotifierSlack          NotifierKind = "slack"
	NotifierDiscord        NotifierKind = "discord"
	NotifierMicrosoftTeams NotifierKind = "microsoftteams"
	NotifierWebhook        NotifierKind = "webhook"
)

// Notifier is a relay proxy notifier of a flagset, called on every flag
// change. Chat kinds use WebhookURL; the webhook kind uses EndpointURL, Secret
// and Headers. A disabled notifier is kept but left out of the relay proxy
// config.
type Notifier struct {
	Name        string            `json:"name" example:"#feature-flags"`
	Kind        NotifierKind      `json:"kind" enums:"slack,discord,microsoftteams,webhook"`
	Enabled     bool              `json:"enabled"`
	WebhookURL  string            `json:"webhookUrl,omitempty"`
	EndpointURL string            `json:"endpointUrl,omitempty"`
	Secret      string            `json:"secret,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// ReplaceNotifiersRequest sets the whole notifier list of a flagset; [] clears
// it, a missing or null list is rejected.
type ReplaceNotifiersRequest struct {
	Notifiers []Notifier `json:"notifiers" validate:"required"`
}

// ExporterKind values are the relay proxy's exporter kinds (ExporterKind in
// go-feature-flag's cmd/relayproxy/config/exporter.go). All of them are
// accepted per flagset.
type ExporterKind string

const (
	ExporterFile             ExporterKind = "file"
	ExporterS3               ExporterKind = "s3"
	ExporterGoogleStorage    ExporterKind = "googleStorage"
	ExporterAzureBlobStorage ExporterKind = "azureBlobStorage"
	ExporterWebhook          ExporterKind = "webhook"
	ExporterLog              ExporterKind = "log"
	ExporterKinesis          ExporterKind = "kinesis"
	ExporterSQS              ExporterKind = "sqs"
	ExporterKafka            ExporterKind = "kafka"
	ExporterPubSub           ExporterKind = "pubsub"
	ExporterBigQuery         ExporterKind = "bigquery"
	ExporterOpenTelemetry    ExporterKind = "opentelemetry"
)

// Exporter is a relay proxy exporter of a flagset: where the evaluation (or
// tracking) events of its flags are sent. Each kind uses a few of the fields,
// listed next to them; the others are dropped on save. A disabled exporter is
// kept but left out of the relay proxy config.
//
// Apart from AccountKey and GoogleCredentials, cloud credentials are not
// stored: the relay proxy reads them from its own environment.
type Exporter struct {
	Name    string       `json:"name" example:"Data lake"`
	Kind    ExporterKind `json:"kind" enums:"file,s3,googleStorage,azureBlobStorage,webhook,log,kinesis,sqs,kafka,pubsub,bigquery,opentelemetry"` //nolint:lll // struct tags cannot be wrapped
	Enabled bool         `json:"enabled"`

	// Every kind for EventType; the bulk kinds (file, s3, googleStorage,
	// azureBlobStorage, webhook, bigquery) for FlushInterval and
	// MaxEventInMemory, as the others send each event at once. Empty or 0
	// keeps the relay proxy's default (feature events,
	// flushed every minute or every 100000 events).
	// EventType "tracking" exports the events applications record with the
	// OpenFeature Tracking API instead of flag evaluations ("feature").
	EventType string `json:"eventType,omitempty" enums:"feature,tracking"`
	// FlushInterval is in milliseconds.
	FlushInterval    int64 `json:"flushInterval,omitempty" example:"60000"`
	MaxEventInMemory int64 `json:"maxEventInMemory,omitempty" example:"100000"`

	// file, s3, googleStorage and azureBlobStorage: the files written.
	// CsvTemplate keeps its line breaks: the relay proxy writes it as is.
	Format                  string `json:"format,omitempty" enums:"json,csv,parquet"`
	Filename                string `json:"filename,omitempty"`
	CsvTemplate             string `json:"csvTemplate,omitempty"`
	ParquetCompressionCodec string `json:"parquetCompressionCodec,omitempty" example:"SNAPPY"`

	// file
	OutputDir string `json:"outputDir,omitempty"`
	// s3 and googleStorage (Bucket), azureBlobStorage (Container, AccountName,
	// AccountKey); Path is the folder inside any of the three.
	Bucket      string `json:"bucket,omitempty"`
	Path        string `json:"path,omitempty"`
	Container   string `json:"container,omitempty"`
	AccountName string `json:"accountName,omitempty"`
	AccountKey  string `json:"accountKey,omitempty"`
	// webhook (EndpointURL, Secret, Headers, Meta) and sqs (QueueURL)
	EndpointURL string            `json:"endpointUrl,omitempty"`
	Secret      string            `json:"secret,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Meta        map[string]string `json:"meta,omitempty"`
	QueueURL    string            `json:"queueUrl,omitempty"`
	// log
	LogFormat string `json:"logFormat,omitempty"`
	// kinesis: one of the two
	StreamArn  string `json:"streamArn,omitempty"`
	StreamName string `json:"streamName,omitempty"`
	// kafka (Topic, Addresses) and pubsub (ProjectID, Topic)
	Topic     string   `json:"topic,omitempty"`
	Addresses []string `json:"addresses,omitempty"`
	// bigquery; GoogleCredentials is the JSON key of a Google service account.
	// No other Google credential type is accepted: workload identity,
	// impersonation and user credentials would make the relay proxy read files
	// or call URLs named in the document. Leave it empty to use the Google
	// identity of the relay proxy's environment instead.
	ProjectID         string `json:"projectId,omitempty"`
	DatasetID         string `json:"datasetId,omitempty"`
	TableName         string `json:"tableName,omitempty"`
	GoogleCredentials string `json:"googleCredentials,omitempty"`
	AutoMigrate       bool   `json:"autoMigrate,omitempty"`
	// opentelemetry
	TracerName string `json:"tracerName,omitempty"`
}

// ReplaceExportersRequest sets the whole exporter list of a flagset; [] clears
// it, a missing or null list is rejected.
type ReplaceExportersRequest struct {
	Exporters []Exporter `json:"exporters" validate:"required"`
}
