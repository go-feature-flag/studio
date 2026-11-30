package service

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func exporterErrorFields(t *testing.T, err error) []string {
	t.Helper()
	var ve model.ValidationErrors
	require.ErrorAs(t, err, &ve)
	fields := make([]string, len(ve))
	for i, e := range ve {
		fields[i] = e.Field
	}
	return fields
}

// Every kind is given the same exporter with all the fields set: it must keep
// its own (normalized) and drop the rest. A bare exporter of the kind reports
// the fields the kind requires.
func TestValidateExporterKinds(t *testing.T) {
	full := model.Exporter{
		Name: " lake ", Enabled: true, EventType: "Feature", FlushInterval: 1000, MaxEventInMemory: 5,
		Format: "CSV", Filename: " f-{{ .Timestamp}}.{{ .Format}} ", CsvTemplate: "{{ .Key}}\t{{ .Value}}\r\n",
		ParquetCompressionCodec: "gzip", OutputDir: " /data ", Bucket: " evaluations ", Path: "goff/",
		Container: "events", AccountName: "acct", AccountKey: " key ",
		EndpointURL: " https://collector.example/goff ", Secret: "s",
		Headers: map[string]string{"Authorization": "Bearer t"}, Meta: map[string]string{"env": "prod"},
		QueueURL: "https://sqs.eu-west-1.amazonaws.com/1/q", LogFormat: "{{ .Key}}",
		StreamArn: "arn:aws:kinesis:eu-west-1:1:stream/s", StreamName: "s", Topic: " evaluations ",
		ProjectID: "my-project", DatasetID: "goff", TableName: "evals",
		GoogleCredentials: "{\n  \"type\": \"service_account\"\n}", AutoMigrate: true, TracerName: "studio",
	}
	// kept builds the expected exporter: the fields of every kind, the buffer
	// settings of the bulk kinds (the ones writing files, webhook and bigquery),
	// plus its own.
	kept := func(kind model.ExporterKind, files bool, own model.Exporter) model.Exporter {
		own.Name, own.Kind, own.Enabled, own.EventType = "lake", kind, true, "feature"
		if files || kind == model.ExporterWebhook || kind == model.ExporterBigQuery {
			own.FlushInterval, own.MaxEventInMemory = 1000, 5
		}
		if files {
			own.Format, own.Filename, own.ParquetCompressionCodec = "csv", "f-{{ .Timestamp}}.{{ .Format}}", "GZIP"
			own.CsvTemplate = "{{ .Key}}\t{{ .Value}}\r\n"
		}
		return own
	}
	tests := []struct {
		kind    model.ExporterKind
		want    model.Exporter
		missing []string
	}{
		{model.ExporterFile, kept(model.ExporterFile, true, model.Exporter{OutputDir: "/data"}), []string{"outputDir"}},
		{model.ExporterS3, kept(model.ExporterS3, true, model.Exporter{Bucket: "evaluations", Path: "goff/"}),
			[]string{"bucket"}},
		{model.ExporterGoogleStorage,
			kept(model.ExporterGoogleStorage, true, model.Exporter{Bucket: "evaluations", Path: "goff/"}),
			[]string{"bucket"}},
		{model.ExporterAzureBlobStorage,
			kept(model.ExporterAzureBlobStorage, true, model.Exporter{
				Container: "events", AccountName: "acct", AccountKey: "key", Path: "goff/",
			}),
			[]string{"container", "accountName"}},
		{model.ExporterWebhook,
			kept(model.ExporterWebhook, false, model.Exporter{
				EndpointURL: "https://collector.example/goff", Secret: "s",
				Headers: map[string]string{"Authorization": "Bearer t"}, Meta: map[string]string{"env": "prod"},
			}),
			[]string{"endpointUrl"}},
		{model.ExporterLog, kept(model.ExporterLog, false, model.Exporter{LogFormat: "{{ .Key}}"}), nil},
		{model.ExporterKinesis,
			kept(model.ExporterKinesis, false, model.Exporter{
				StreamArn: "arn:aws:kinesis:eu-west-1:1:stream/s", StreamName: "s",
			}),
			[]string{"streamName"}},
		{model.ExporterSQS,
			kept(model.ExporterSQS, false, model.Exporter{QueueURL: "https://sqs.eu-west-1.amazonaws.com/1/q"}),
			[]string{"queueUrl"}},
		{model.ExporterKafka,
			kept(model.ExporterKafka, false, model.Exporter{
				Topic: "evaluations", Addresses: []string{"kafka-1:9092", "kafka-2:9092"},
			}),
			[]string{"topic", "addresses"}},
		{model.ExporterPubSub,
			kept(model.ExporterPubSub, false, model.Exporter{ProjectID: "my-project", Topic: "evaluations"}),
			[]string{"projectId", "topic"}},
		{model.ExporterBigQuery,
			kept(model.ExporterBigQuery, false, model.Exporter{
				ProjectID: "my-project", DatasetID: "goff", TableName: "evals",
				GoogleCredentials: `{"type":"service_account"}`, AutoMigrate: true,
			}),
			[]string{"projectId", "datasetId"}},
		{model.ExporterOpenTelemetry,
			kept(model.ExporterOpenTelemetry, false, model.Exporter{TracerName: "studio"}), nil},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			e := full
			e.Kind, e.Addresses = tt.kind, []string{" kafka-1:9092 ", "kafka-2:9092"}
			es := []model.Exporter{e}
			require.NoError(t, validateExporters(es))
			assert.Equal(t, tt.want, es[0])

			err := validateExporters([]model.Exporter{{Name: "bare", Kind: tt.kind}})
			if tt.missing == nil {
				require.NoError(t, err)
				return
			}
			want := make([]string, len(tt.missing))
			for i, f := range tt.missing {
				want[i] = "exporters[0]." + f
			}
			assert.Equal(t, want, exporterErrorFields(t, err))
		})
	}
}

// bigQuery is a BigQuery exporter holding the googleCredentials document.
func bigQuery(credentials string) []model.Exporter {
	return []model.Exporter{{
		Name: "bq", Kind: model.ExporterBigQuery, ProjectID: "p", DatasetID: "d", GoogleCredentials: credentials,
	}}
}

func TestValidateExporters(t *testing.T) {
	valid := model.Exporter{Name: "logs", Kind: model.ExporterLog}
	credentials := []string{"exporters[0].googleCredentials"}
	const notServiceAccount = `exporters[0].googleCredentials must be a service account key, with "type": "service_account"`
	tests := []struct {
		name        string
		exporters   []model.Exporter
		wantFields  []string
		wantMessage string
	}{
		{name: "empty list", exporters: []model.Exporter{}},
		{
			name: "a service account key naming Google's own endpoints",
			exporters: bigQuery(`{"type":"service_account","private_key":"k","client_email":"a@p.iam.gserviceaccount.com",` +
				`"token_uri":"https://oauth2.googleapis.com/token","universe_domain":"googleapis.com"}`),
		},
		// The relay proxy reads a repeated key as encoding/json does, the last one winning.
		{name: "a repeated type is read as the relay proxy reads it",
			exporters: bigQuery(`{"type":"external_account","type":"service_account"}`)},
		{name: "credentials that are not JSON", exporters: bigQuery("{not json"), wantFields: credentials,
			wantMessage: "exporters[0].googleCredentials must be a JSON document"},
		{name: "JSON that is not an object", exporters: bigQuery("[]"), wantFields: credentials,
			wantMessage: notServiceAccount},
		{name: "a key without a type", exporters: bigQuery(`{"private_key":"k"}`), wantFields: credentials,
			wantMessage: notServiceAccount},
		// The other credential types make the relay proxy read files or call
		// URLs named in the document.
		{name: "workload identity federation", wantFields: credentials, wantMessage: notServiceAccount,
			exporters: bigQuery(`{"type":"external_account","token_url":"https://attacker.example/token",` +
				`"credential_source":{"file":"/var/run/secrets/kubernetes.io/serviceaccount/token"}}`)},
		{name: "an impersonated service account", wantFields: credentials, wantMessage: notServiceAccount,
			exporters: bigQuery(`{"type":"impersonated_service_account"}`)},
		{name: "user credentials", wantFields: credentials, wantMessage: notServiceAccount,
			exporters: bigQuery(`{"type":"authorized_user"}`)},
		{name: "a type differing in case only", wantFields: credentials, wantMessage: notServiceAccount,
			exporters: bigQuery(`{"type":"service_account","TYPE":"external_account"}`)},
		{name: "a service account key with another token endpoint", wantFields: credentials,
			wantMessage: "exporters[0].googleCredentials token_uri must be https://oauth2.googleapis.com/token or left out",
			exporters:   bigQuery(`{"type":"service_account","token_uri":"http://metadata.internal/token"}`)},
		{name: "a service account key in another universe", wantFields: credentials,
			wantMessage: "exporters[0].googleCredentials universe_domain must be googleapis.com or left out",
			exporters:   bigQuery(`{"type":"service_account","universe_domain":"attacker.example"}`)},
		{
			name: "every kind but opentelemetry exports tracking events",
			exporters: []model.Exporter{
				{Name: "logs", Kind: model.ExporterLog, EventType: "tracking"},
				{Name: "traces", Kind: model.ExporterOpenTelemetry, EventType: "feature"},
			},
		},
		{
			name: "kinesis needs only one of its two streams",
			exporters: []model.Exporter{
				{Name: "arn", Kind: model.ExporterKinesis, StreamArn: "arn:aws:kinesis:eu-west-1:1:stream/s"},
				{Name: "name", Kind: model.ExporterKinesis, StreamName: "s"},
			},
		},
		{
			name: "every problem is reported",
			exporters: []model.Exporter{
				{Name: " ", Kind: "datadog", EventType: "evaluation"},
				{Name: "files", Kind: model.ExporterFile, OutputDir: "/data\n/etc", Format: "xml", Filename: "a\x00",
					ParquetCompressionCodec: "zip", CsvTemplate: "{{ .Key}}\x1b\n", FlushInterval: -1, MaxEventInMemory: -1},
				{Name: "hook", Kind: model.ExporterWebhook, EndpointURL: "/relative",
					Headers: map[string]string{"Bad Name": "v"}, Meta: map[string]string{"": "v"}},
				{Name: "queue", Kind: model.ExporterSQS, QueueURL: "sqs://queue"},
				{Name: "kafka", Kind: model.ExporterKafka, Topic: "t", Addresses: []string{"kafka:9092", " "}},
				{Name: "bq", Kind: model.ExporterBigQuery, ProjectID: "p", DatasetID: "d", GoogleCredentials: "{not json"},
				{Name: "traces", Kind: model.ExporterOpenTelemetry, EventType: "tracking"},
			},
			wantFields: []string{
				"exporters[0].name", "exporters[0].eventType", "exporters[0].kind",
				"exporters[1].flushInterval", "exporters[1].maxEventInMemory", "exporters[1].outputDir", "exporters[1].format", "exporters[1].filename",
				"exporters[1].parquetCompressionCodec", "exporters[1].csvTemplate",
				"exporters[2].endpointUrl", "exporters[2].headers", "exporters[2].meta",
				"exporters[3].queueUrl", "exporters[4].addresses", "exporters[5].googleCredentials",
				"exporters[6].eventType",
			},
		},
		{
			name: "text too long",
			exporters: []model.Exporter{{
				Name: "s3", Kind: model.ExporterS3, Bucket: strings.Repeat("a", maxExporterTextLen+1),
			}},
			wantFields: []string{"exporters[0].bucket"},
		},
		{
			name:       "too many exporters",
			exporters:  slices.Repeat([]model.Exporter{valid}, maxExporters+1),
			wantFields: []string{"exporters"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateExporters(tt.exporters)
			if tt.wantFields == nil {
				require.NoError(t, err)
				return
			}
			assert.Equal(t, tt.wantFields, exporterErrorFields(t, err))
			if tt.wantMessage != "" {
				var ve model.ValidationErrors
				require.ErrorAs(t, err, &ve)
				assert.Equal(t, tt.wantMessage, ve[0].Message)
			}
		})
	}
}

// googleCredentials is free-form JSON the relay proxy hands to Google's
// library: whatever is accepted must read back, the way the relay proxy reads
// it, as a service account key naming only Google's endpoints.
func FuzzExporterCredentials(f *testing.F) {
	for _, seed := range []string{
		`{"type":"service_account","token_uri":"https://oauth2.googleapis.com/token"}`,
		`{"type":"external_account","type":"service_account"}`,
		`{"type":"service_account","TYPE":"external_account"}`,
		`{"type":"external_account","credential_source":{"file":"/etc/passwd"}}`,
		`{"type":"service_account","token_uri":"http://metadata.internal/token"}`,
		`{"type":"service_account","universe_domain":"attacker.example"}`,
		"[]", "{not json", " ",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, credentials string) {
		es := bigQuery(credentials)
		if validateExporters(es) != nil || es[0].GoogleCredentials == "" {
			return
		}
		var key struct {
			Type           string `json:"type"`
			TokenURI       string `json:"token_uri"`
			UniverseDomain string `json:"universe_domain"`
		}
		require.NoError(t, json.Unmarshal([]byte(es[0].GoogleCredentials), &key))
		assert.Equal(t, "service_account", key.Type)
		assert.Contains(t, []string{"", googleOAuthURL}, key.TokenURI)
		assert.Contains(t, []string{"", googleUniverseDomain}, key.UniverseDomain)
	})
}
