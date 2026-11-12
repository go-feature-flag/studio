package service

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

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
		Name: " lake ", Enabled: true, EventType: "Tracking", FlushInterval: 1000, MaxEventInMemory: 5,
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
	// kept builds the expected exporter: the fields of every kind, plus its own.
	kept := func(kind model.ExporterKind, files bool, own model.Exporter) model.Exporter {
		own.Name, own.Kind, own.Enabled, own.EventType = "lake", kind, true, "tracking"
		own.FlushInterval, own.MaxEventInMemory = 1000, 5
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

func TestValidateExporters(t *testing.T) {
	valid := model.Exporter{Name: "logs", Kind: model.ExporterLog}
	tests := []struct {
		name       string
		exporters  []model.Exporter
		wantFields []string
	}{
		{name: "empty list", exporters: []model.Exporter{}},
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
				{Name: " ", Kind: "datadog", EventType: "evaluation", FlushInterval: -1, MaxEventInMemory: -1},
				{Name: "files", Kind: model.ExporterFile, OutputDir: "/data\n/etc", Format: "xml", Filename: "a\x00",
					ParquetCompressionCodec: "zip", CsvTemplate: "{{ .Key}}\x1b\n"},
				{Name: "hook", Kind: model.ExporterWebhook, EndpointURL: "/relative",
					Headers: map[string]string{"Bad Name": "v"}, Meta: map[string]string{"": "v"}},
				{Name: "queue", Kind: model.ExporterSQS, QueueURL: "sqs://queue"},
				{Name: "kafka", Kind: model.ExporterKafka, Topic: "t", Addresses: []string{"kafka:9092", " "}},
				{Name: "bq", Kind: model.ExporterBigQuery, ProjectID: "p", DatasetID: "d", GoogleCredentials: "{not json"},
			},
			wantFields: []string{
				"exporters[0].name", "exporters[0].eventType", "exporters[0].flushInterval",
				"exporters[0].maxEventInMemory", "exporters[0].kind",
				"exporters[1].outputDir", "exporters[1].format", "exporters[1].filename",
				"exporters[1].parquetCompressionCodec", "exporters[1].csvTemplate",
				"exporters[2].endpointUrl", "exporters[2].headers", "exporters[2].meta",
				"exporters[3].queueUrl", "exporters[4].addresses", "exporters[5].googleCredentials",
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
		})
	}
}

// An exporter is free-form input that ends up in goff-proxy.yaml: whatever
// passes validation must render to YAML that reads back the same values.
func FuzzExporterRendering(f *testing.F) {
	for _, seed := range [][3]string{
		{"Lake", "evaluations", "{{ .Key}};{{ .Value}}\n"},
		{"a\nkind: log", "dir: [1] #comment", "\"a: b\"\t{{ .Key}}\r\n"},
		{" ", "\u2028x\x85", "'\n- kind: log"},
	} {
		f.Add(seed[0], seed[1], seed[2])
	}
	f.Fuzz(func(t *testing.T, name, text, template string) {
		es := []model.Exporter{
			{Name: name, Kind: model.ExporterFile, Enabled: true, OutputDir: text, Filename: text, CsvTemplate: template},
			{
				Name: name, Kind: model.ExporterWebhook, Enabled: true, EndpointURL: "https://collector.example",
				Secret: template, Meta: map[string]string{"k": text},
			},
			{Name: name, Kind: model.ExporterKafka, Enabled: true, Topic: text, Addresses: []string{text}},
		}
		// JSON decoding already turns invalid UTF-8 into U+FFFD before validation.
		if validateExporters(es) != nil || !utf8.ValidString(template) {
			return
		}
		_, got := parseRelayProxyConfig(t, []model.RelayProxyFlagset{
			{ID: "id-1", Name: "prod", TeamName: "T", APIKeys: []string{"goff_a"}, Exporters: es},
		})
		require.Len(t, got.FlagSets, 1)
		assert.Equal(t, []relayProxyExporter{
			{Kind: "file", OutputDir: es[0].OutputDir, Filename: es[0].Filename, CsvTemplate: template},
			{
				Kind: "webhook", EndpointURL: "https://collector.example", Secret: template,
				Meta: map[string]string{"k": text},
			},
			{Kind: "kafka", Kafka: relayProxyKafka{Topic: es[2].Topic, Addresses: es[2].Addresses}},
		}, got.FlagSets[0].Exporters)
	})
}
