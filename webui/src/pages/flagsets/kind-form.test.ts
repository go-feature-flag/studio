import { describe, it, expect } from "vitest";
import { EXPORTER_KINDS } from "@/config/exporters";
import { NOTIFIER_KINDS } from "@/config/notifiers";
import type { Exporter, ExporterKind, Notifier, NotifierKind } from "@/types/api";
import { canSave, fieldProblem, fromValues, isHttpUrl, toValues } from "./kind-form";
import type { Field, FieldValues } from "./kind-form";

const EXPORTER_KIND_ORDER = Object.keys(EXPORTER_KINDS) as ExporterKind[];
const fieldsOf = (kind: ExporterKind) => EXPORTER_KINDS[kind].fields;

// One exporter per kind with every field the kind takes.
const full: Record<ExporterKind, Exporter> = {
  s3: { name: "Lake", kind: "s3", enabled: true, bucket: "evaluations", path: "goff", format: "parquet", parquetCompressionCodec: "GZIP" },
  googleStorage: { name: "GCS", kind: "googleStorage", enabled: true, bucket: "evaluations", filename: "f.{{ .Format}}" },
  azureBlobStorage: {
    name: "Azure",
    kind: "azureBlobStorage",
    enabled: false,
    container: "events",
    accountName: "acct",
    accountKey: " k3y== ",
    format: "csv",
    csvTemplate: "{{ .Key}};{{ .Value}}\n",
  },
  bigquery: {
    name: "Warehouse",
    kind: "bigquery",
    enabled: true,
    projectId: "my-project",
    datasetId: "goff",
    tableName: "evals",
    googleCredentials: '{"type":"service_account"}',
    autoMigrate: true,
  },
  kafka: { name: "Kafka", kind: "kafka", enabled: true, topic: "evaluations", addresses: ["kafka-1:9092", "kafka-2:9092"] },
  kinesis: { name: "Stream", kind: "kinesis", enabled: true, streamArn: "arn:aws:kinesis:eu-west-1:1:stream/s" },
  sqs: { name: "Queue", kind: "sqs", enabled: true, queueUrl: "https://sqs.eu-west-1.amazonaws.com/1/q" },
  pubsub: { name: "PubSub", kind: "pubsub", enabled: true, projectId: "my-project", topic: "evaluations" },
  webhook: {
    name: "Collector",
    kind: "webhook",
    enabled: true,
    endpointUrl: "https://collector.example/goff",
    secret: "s3cret",
    headers: { Authorization: "Bearer t" },
    meta: { env: "prod" },
  },
  opentelemetry: { name: "Traces", kind: "opentelemetry", enabled: true, tracerName: "studio" },
  file: {
    name: "Disk",
    kind: "file",
    enabled: true,
    outputDir: "/data",
    eventType: "tracking",
    flushInterval: 1000,
    maxEventInMemory: 5,
  },
  log: { name: "Logs", kind: "log", enabled: true, logFormat: "{{ .Key}}" },
};

describe("exporter kinds", () => {
  it("offers the 12 relay proxy kinds", () => {
    expect(EXPORTER_KIND_ORDER).toHaveLength(12);
    expect([...EXPORTER_KIND_ORDER].sort()).toEqual(Object.keys(full).sort());
  });

  const bulk: ExporterKind[] = ["file", "s3", "googleStorage", "azureBlobStorage", "webhook", "bigquery"];
  for (const kind of EXPORTER_KIND_ORDER) {
    it(`${kind}: buffer settings ${bulk.includes(kind) ? "offered" : "left out, it sends each event at once"}`, () => {
      const keys = fieldsOf(kind).map((f) => f.key);
      // The event type comes from the block the exporter is added from.
      expect(keys).not.toContain("eventType");
      expect(keys.includes("flushInterval")).toBe(bulk.includes(kind));
      expect(keys.includes("maxEventInMemory")).toBe(bulk.includes(kind));
    });

    it(`${kind}: the form gives back the exporter it was filled from`, () => {
      const e = full[kind];
      const values = toValues(EXPORTER_KINDS[kind], e);
      expect(canSave(EXPORTER_KINDS[kind], e.name, values)).toBe(true);
      expect(fromValues(EXPORTER_KINDS[kind], e, values)).toEqual(e);
    });

    it(`${kind}: a blank form saves only when the kind requires nothing`, () => {
      const def = EXPORTER_KINDS[kind];
      const blank = toValues(def, { name: "x", kind, enabled: true });
      const needsNothing = !def.anyOf && def.fields.every((f) => !f.required);
      expect(canSave(def, "x", blank)).toBe(needsNothing);
      expect(canSave(def, " ", toValues(def, full[kind]))).toBe(false);
    });

    it(`${kind}: ${kind === "opentelemetry" ? "feature events only" : "offered for tracking events too"}`, () => {
      expect(EXPORTER_KINDS[kind].featureOnly === true).toBe(kind === "opentelemetry");
    });
  }

  const targets: { kind: ExporterKind; e?: Exporter; want: string | undefined }[] = [
    { kind: "s3", want: "evaluations/goff" },
    { kind: "googleStorage", want: "evaluations" },
    { kind: "azureBlobStorage", want: "events" },
    { kind: "bigquery", want: "my-project.goff" },
    { kind: "bigquery", e: { ...full.bigquery, datasetId: undefined }, want: undefined },
    { kind: "kafka", want: "evaluations" },
    { kind: "kinesis", want: "arn:aws:kinesis:eu-west-1:1:stream/s" },
    { kind: "sqs", want: "https://sqs.eu-west-1.amazonaws.com/1/q" },
    { kind: "pubsub", want: "evaluations" },
    { kind: "webhook", want: "https://collector.example/goff" },
    { kind: "opentelemetry", want: "studio" },
    { kind: "file", want: "/data" },
    { kind: "log", want: undefined },
  ];
  for (const tt of targets) {
    it(`${tt.kind}: target is ${tt.want}`, () => expect(EXPORTER_KINDS[tt.kind].target(tt.e ?? full[tt.kind])).toBe(tt.want));
  }
});

// One notifier per kind with every field the kind takes.
const notifiers: Record<NotifierKind, Notifier> = {
  slack: { name: "#flags", kind: "slack", enabled: true, webhookUrl: "https://hooks.slack.com/x" },
  discord: { name: "Discord", kind: "discord", enabled: false, webhookUrl: "https://discord.com/api/webhooks/x" },
  microsoftteams: { name: "Teams", kind: "microsoftteams", enabled: true, webhookUrl: "https://x.webhook.office.com/y" },
  webhook: {
    name: "Audit",
    kind: "webhook",
    enabled: true,
    endpointUrl: "https://audit.example/goff",
    secret: " s3cret ",
    headers: { Authorization: "Bearer t" },
  },
};

describe("notifier kinds", () => {
  for (const kind of Object.keys(NOTIFIER_KINDS) as NotifierKind[]) {
    const def = NOTIFIER_KINDS[kind];
    const n = notifiers[kind];
    it(`${kind}: the form gives back the notifier it was filled from`, () => {
      const values = toValues(def, n);
      expect(canSave(def, n.name, values)).toBe(true);
      expect(fromValues(def, n, values)).toEqual(n);
    });
    it(`${kind}: a blank form can't be saved, it needs a URL`, () => {
      expect(canSave(def, "x", toValues(def, { name: "x", kind, enabled: true }))).toBe(false);
    });
    it(`${kind}: target is its URL`, () => expect(def.target(n)).toBe(n.webhookUrl ?? n.endpointUrl));
  }

  it("a chat kind keeps only its webhook URL", () => {
    expect(fromValues(NOTIFIER_KINDS.slack, notifiers.slack, { webhookUrl: " https://x.example ", secret: "k" })).toEqual({
      ...notifiers.slack,
      webhookUrl: "https://x.example",
    });
  });
});

describe("fromValues", () => {
  const tests: { name: string; base: Exporter; values: FieldValues<Exporter>; want: Exporter }[] = [
    {
      name: "trims text, keeps a secret and a template as typed, drops what is empty",
      base: { name: " Azure ", kind: "azureBlobStorage", enabled: true },
      values: { container: " events ", accountName: "acct", accountKey: " k ", path: " ", format: "csv", csvTemplate: "{{ .Key}}\n" },
      want: {
        name: "Azure",
        kind: "azureBlobStorage",
        enabled: true,
        container: "events",
        accountName: "acct",
        accountKey: " k ",
        format: "csv",
        csvTemplate: "{{ .Key}}\n",
      },
    },
    {
      name: "leaves out the options of another format",
      base: { name: "Lake", kind: "s3", enabled: true },
      values: { bucket: "b", format: "json", csvTemplate: "{{ .Key}}\n", parquetCompressionCodec: "GZIP" },
      want: { name: "Lake", kind: "s3", enabled: true, bucket: "b", format: "json" },
    },
    {
      name: "splits brokers per line, and a kind sending each event at once has no buffer settings",
      base: { name: "Kafka", kind: "kafka", enabled: false },
      values: { topic: "t", addresses: " kafka-1:9092 \n\nkafka-2:9092\n", flushInterval: "500", maxEventInMemory: "250" },
      want: { name: "Kafka", kind: "kafka", enabled: false, topic: "t", addresses: ["kafka-1:9092", "kafka-2:9092"] },
    },
    {
      name: "a bulk kind keeps its buffer settings, a zero meaning the default",
      base: { name: "Lake", kind: "s3", enabled: true },
      values: { bucket: "b", flushInterval: "0", maxEventInMemory: "250" },
      want: { name: "Lake", kind: "s3", enabled: true, bucket: "b", maxEventInMemory: 250 },
    },
    {
      name: "ignores values of fields the kind does not have",
      base: { name: "Logs", kind: "log", enabled: true },
      values: { bucket: "leftover", headers: [{ name: "X", value: "y" }] },
      want: { name: "Logs", kind: "log", enabled: true },
    },
    {
      name: "keeps named header rows only, and no metadata when it has none",
      base: { name: "Hook", kind: "webhook", enabled: true },
      values: {
        endpointUrl: "https://x.example",
        headers: [
          { name: " X-Team ", value: "web" },
          { name: " ", value: "dropped" },
        ],
      },
      want: { name: "Hook", kind: "webhook", enabled: true, endpointUrl: "https://x.example", headers: { "X-Team": "web" } },
    },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(fromValues(EXPORTER_KINDS[tt.base.kind], tt.base, tt.values)).toEqual(tt.want));
  }
});

describe("fieldProblem", () => {
  const field = (kind: ExporterKind, key: string) => fieldsOf(kind).find((f) => f.key === key) as Field<Exporter>;
  const tests: { name: string; kind: ExporterKind; key: string; values: FieldValues<Exporter>; want: "required" | "invalid" | undefined }[] = [
    { name: "required text left blank", kind: "s3", key: "bucket", values: { bucket: " " }, want: "required" },
    { name: "optional text left blank", kind: "s3", key: "path", values: { path: "" }, want: undefined },
    { name: "relative URL", kind: "sqs", key: "queueUrl", values: { queueUrl: "queue" }, want: "invalid" },
    { name: "http URL", kind: "webhook", key: "endpointUrl", values: { endpointUrl: "http://x.example" }, want: undefined },
    { name: "negative number", kind: "file", key: "flushInterval", values: { flushInterval: "-1" }, want: "invalid" },
    { name: "decimal number", kind: "file", key: "maxEventInMemory", values: { maxEventInMemory: "1.5" }, want: "invalid" },
    { name: "whole number", kind: "file", key: "flushInterval", values: { flushInterval: "500" }, want: undefined },
    { name: "broken JSON", kind: "bigquery", key: "googleCredentials", values: { googleCredentials: "{" }, want: "invalid" },
    ...[
      { name: "service account key", credentials: '{"type":"service_account","private_key":"k"}', want: undefined },
      {
        name: "service account key naming Google's endpoints",
        credentials: '{"type":"service_account","token_uri":"https://oauth2.googleapis.com/token","universe_domain":"googleapis.com"}',
        want: undefined,
      },
      { name: "JSON that is not an object", credentials: "[]", want: "invalid" as const },
      { name: "JSON without a type", credentials: '{"a":1}', want: "invalid" as const },
      // These credential types make the relay proxy read files or call URLs named in the document.
      {
        name: "workload identity federation",
        credentials: '{"type":"external_account","credential_source":{"file":"/etc/passwd"}}',
        want: "invalid" as const,
      },
      { name: "impersonated service account", credentials: '{"type":"impersonated_service_account"}', want: "invalid" as const },
      { name: "user credentials", credentials: '{"type":"authorized_user"}', want: "invalid" as const },
      {
        name: "service account key with another token endpoint",
        credentials: '{"type":"service_account","token_uri":"http://metadata.internal/token"}',
        want: "invalid" as const,
      },
      {
        name: "service account key in another universe",
        credentials: '{"type":"service_account","universe_domain":"attacker.example"}',
        want: "invalid" as const,
      },
    ].map(({ name, credentials, want }) => ({
      name,
      kind: "bigquery" as const,
      key: "googleCredentials",
      values: { googleCredentials: credentials },
      want,
    })),
    { name: "only blank broker lines", kind: "kafka", key: "addresses", values: { addresses: " \n " }, want: "required" },
    { name: "a hidden field is never a problem", kind: "s3", key: "csvTemplate", values: { format: "json" }, want: undefined },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(fieldProblem(field(tt.kind, tt.key), tt.values)).toBe(tt.want));
  }

  it("kinesis needs its stream name or its ARN", () => {
    const kinesis = EXPORTER_KINDS.kinesis;
    expect(canSave(kinesis, "s", { streamName: "", streamArn: " " })).toBe(false);
    expect(canSave(kinesis, "s", { streamName: "events" })).toBe(true);
    expect(canSave(kinesis, "s", { streamArn: "arn:aws:kinesis:eu-west-1:1:stream/s" })).toBe(true);
  });
});

describe("isHttpUrl", () => {
  const tests = [
    { in: "https://hooks.slack.com/x", want: true },
    { in: " http://localhost:8080/hook ", want: true },
    { in: "ftp://x.example", want: false },
    { in: "hooks.slack.com/x", want: false },
    { in: "", want: false },
    { in: undefined, want: false },
  ];
  for (const tt of tests) {
    it(`${JSON.stringify(tt.in)} -> ${tt.want}`, () => expect(isHttpUrl(tt.in)).toBe(tt.want));
  }
});
