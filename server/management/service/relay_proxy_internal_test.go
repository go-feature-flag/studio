package service

import (
	"encoding/json"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRelayProxyExporters(t *testing.T) {
	tests := []struct {
		name      string
		exporters []model.Exporter
		want      string
	}{
		{"none", nil, `null`},
		{"disabled ones are left out", []model.Exporter{{Name: "off", Kind: model.ExporterLog}}, `null`},
		{
			name: "every kind under the relay proxy's names",
			exporters: []model.Exporter{
				{
					Name: "Disk", Kind: model.ExporterFile, Enabled: true, EventType: "tracking", FlushInterval: 1000,
					MaxEventInMemory: 5, OutputDir: "/data", Format: "csv", Filename: "f-{{ .Timestamp}}.{{ .Format}}",
					CsvTemplate: "{{ .Key}}\t{{ .Value}}\r\n", ParquetCompressionCodec: "GZIP",
				},
				{Name: "Lake", Kind: model.ExporterS3, Enabled: true, Bucket: "evaluations", Path: "goff/"},
				{Name: "GCS", Kind: model.ExporterGoogleStorage, Enabled: true, Bucket: "evaluations"},
				{
					Name: "Azure", Kind: model.ExporterAzureBlobStorage, Enabled: true, Container: "events",
					AccountName: "acct", AccountKey: "k3y==",
				},
				{
					Name: "Collector", Kind: model.ExporterWebhook, Enabled: true, EndpointURL: "https://collector.example/goff",
					Secret: "shh", Headers: map[string]string{"Authorization": "Bearer t"}, Meta: map[string]string{"env": "prod"},
				},
				{Name: "Logs", Kind: model.ExporterLog, Enabled: true, LogFormat: `flag="{{ .Key}}"`},
				{Name: "Stream", Kind: model.ExporterKinesis, Enabled: true, StreamArn: "arn:aws:kinesis:eu-west-1:1:stream/s"},
				{Name: "Queue", Kind: model.ExporterSQS, Enabled: true, QueueURL: "https://sqs.eu-west-1.amazonaws.com/1/q"},
				{Name: "Kafka", Kind: model.ExporterKafka, Enabled: true, Topic: "evaluations", Addresses: []string{"k1:9092", "k2:9092"}},
				{Name: "PubSub", Kind: model.ExporterPubSub, Enabled: true, ProjectID: "my-project", Topic: "evaluations"},
				{
					Name: "Warehouse", Kind: model.ExporterBigQuery, Enabled: true, ProjectID: "my-project", DatasetID: "goff",
					TableName: "evals", GoogleCredentials: `{"type":"service_account"}`, AutoMigrate: true,
				},
				{Name: "Traces", Kind: model.ExporterOpenTelemetry, Enabled: true, TracerName: "studio"},
			},
			want: `[
				{"kind":"file","eventType":"tracking","flushInterval":1000,"maxEventInMemory":5,"outputDir":"/data",
				 "format":"csv","filename":"f-{{ .Timestamp}}.{{ .Format}}","csvTemplate":"{{ .Key}}\t{{ .Value}}\r\n",
				 "parquetCompressionCodec":"GZIP"},
				{"kind":"s3","bucket":"evaluations","path":"goff/"},
				{"kind":"googleStorage","bucket":"evaluations"},
				{"kind":"azureBlobStorage","container":"events","accountName":"acct","accountKey":"k3y=="},
				{"kind":"webhook","endpointUrl":"https://collector.example/goff","secret":"shh",
				 "headers":{"Authorization":["Bearer t"]},"meta":{"env":"prod"}},
				{"kind":"log","logFormat":"flag=\"{{ .Key}}\""},
				{"kind":"kinesis","streamArn":"arn:aws:kinesis:eu-west-1:1:stream/s"},
				{"kind":"sqs","queueUrl":"https://sqs.eu-west-1.amazonaws.com/1/q"},
				{"kind":"kafka","kafka":{"topic":"evaluations","addresses":["k1:9092","k2:9092"]}},
				{"kind":"pubsub","projectID":"my-project","topic":"evaluations"},
				{"kind":"bigquery","projectID":"my-project","datasetID":"goff","tableName":"evals",
				 "googleCredentials":"{\"type\":\"service_account\"}","autoMigrate":true},
				{"kind":"opentelemetry","tracerName":"studio"}]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(relayProxyExporters(tt.exporters))
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(b))
		})
	}
}
