// The relay proxy's exporter kinds: logo, form fields and target of each. The
// exporters tab and dialog are built from this table; labels and hints are in
// i18n (flagset.settings.exporters). Adding a kind: add it to ExporterKind
// (types/api.ts), here, to en.json, and to the server's validateExporters.

import { FolderIcon, ScrollTextIcon, WebhookIcon } from "lucide-react";
import azureLogo from "@/assets/exporters/azureBlobStorage.png";
import bigqueryLogo from "@/assets/exporters/bigquery.png";
import gcsLogo from "@/assets/exporters/googleStorage.png";
import kafkaLogo from "@/assets/exporters/kafka.png";
import kinesisLogo from "@/assets/exporters/kinesis.png";
import otelLogo from "@/assets/exporters/opentelemetry.png";
import pubsubLogo from "@/assets/exporters/pubsub.png";
import s3Logo from "@/assets/exporters/s3.png";
import sqsLogo from "@/assets/exporters/sqs.png";
import type { Field, FieldKey, KindDef } from "@/pages/flagsets/kind-form";
import type { Exporter, ExporterKind } from "@/types/api";

type ExporterField = Field<Exporter>;

const text = (key: FieldKey<Exporter>, placeholder?: string): ExporterField => ({ key, type: "text", placeholder });
const required = (key: FieldKey<Exporter>, placeholder?: string): ExporterField => ({
  ...text(key, placeholder),
  required: true,
});

// Options of the kinds that write files.
const FILES: ExporterField[] = [
  { key: "format", type: "select", options: ["json", "csv", "parquet"], placeholder: "json", advanced: true },
  {
    key: "filename",
    type: "text",
    placeholder: "flag-variation-{{ .Hostname}}-{{ .Timestamp}}.{{ .Format}}",
    advanced: true,
  },
  {
    key: "csvTemplate",
    type: "template",
    placeholder: "{{ .Kind}};{{ .ContextKind}};{{ .UserKey}};{{ .CreationDate}};{{ .Key}};{{ .Variation}};{{ .Value}};{{ .Default}};{{ .Source}}",
    advanced: true,
    when: { key: "format", is: "csv" },
  },
  {
    key: "parquetCompressionCodec",
    type: "select",
    options: ["UNCOMPRESSED", "SNAPPY", "GZIP", "LZO", "BROTLI", "LZ4", "ZSTD", "LZ4_RAW"],
    placeholder: "SNAPPY",
    advanced: true,
    when: { key: "format", is: "parquet" },
  },
];

// Buffer settings, for the kinds the relay proxy buffers (the exporter IsBulk
// in go-feature-flag) only: the others send each event at once.
const BUFFER: ExporterField[] = [
  { key: "flushInterval", type: "number", placeholder: "60000", advanced: true },
  { key: "maxEventInMemory", type: "number", placeholder: "100000", advanced: true },
];

const bucket = (e: Exporter) => (e.bucket && e.path ? `${e.bucket}/${e.path}` : e.bucket);

export const EXPORTER_KINDS: Record<ExporterKind, KindDef<Exporter>> = {
  s3: { logo: s3Logo, fields: [required("bucket"), text("path"), ...FILES, ...BUFFER], target: bucket },
  googleStorage: { logo: gcsLogo, fields: [required("bucket"), text("path"), ...FILES, ...BUFFER], target: bucket },
  azureBlobStorage: {
    logo: azureLogo,
    fields: [
      required("container"),
      required("accountName"),
      { key: "accountKey", type: "secret" },
      text("path"),
      ...FILES,
      ...BUFFER,
    ],
    target: (e) => e.container,
  },
  bigquery: {
    logo: bigqueryLogo,
    fields: [
      required("projectId"),
      required("datasetId"),
      text("tableName", "feature_flag_evaluations"),
      { key: "googleCredentials", type: "serviceAccountKey" },
      { key: "autoMigrate", type: "switch" },
      ...BUFFER,
    ],
    target: (e) => (e.projectId && e.datasetId ? `${e.projectId}.${e.datasetId}` : undefined),
  },
  kafka: {
    logo: kafkaLogo,
    fields: [required("topic"), { key: "addresses", type: "list", required: true, placeholder: "kafka-1:9092\nkafka-2:9092" }],
    target: (e) => e.topic,
  },
  kinesis: {
    logo: kinesisLogo,
    fields: [text("streamName"), text("streamArn")],
    anyOf: ["streamName", "streamArn"],
    target: (e) => e.streamName || e.streamArn,
  },
  sqs: { logo: sqsLogo, fields: [{ key: "queueUrl", type: "url", required: true }], target: (e) => e.queueUrl },
  pubsub: { logo: pubsubLogo, fields: [required("projectId"), required("topic")], target: (e) => e.topic },
  webhook: {
    logo: WebhookIcon,
    fields: [
      { key: "endpointUrl", type: "url", required: true },
      { key: "secret", type: "secret" },
      { key: "headers", type: "pairs" },
      { key: "meta", type: "pairs" },
      ...BUFFER,
    ],
    target: (e) => e.endpointUrl,
  },
  // The OpenTelemetry exporter drops everything but flag evaluations.
  opentelemetry: {
    logo: otelLogo,
    fields: [text("tracerName", "go-feature-flag")],
    featureOnly: true,
    target: (e) => e.tracerName,
  },
  file: {
    logo: FolderIcon,
    fields: [required("outputDir", "/var/log/goff"), ...FILES, ...BUFFER],
    target: (e) => e.outputDir,
  },
  log: {
    logo: ScrollTextIcon,
    fields: [text("logFormat", '[{{ .FormattedDate}}] user="{{ .UserKey}}", flag="{{ .Key}}", value="{{ .Value}}"')],
    target: () => undefined,
  },
};
