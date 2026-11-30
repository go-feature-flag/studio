// The relay proxy's exporter kinds and the fields each one takes, as data: the
// exporter dialog renders its form from this table, and the same table turns
// the form back into an Exporter. It mirrors validateExporters on the server
// (service/flagset_exporters.go), which stays the authority.

import type { Exporter, ExporterKind } from "@/types/api";
import { fromRows, toRows } from "./key-value-rows";
import type { Row } from "./key-value-rows";
import { isHttpUrl } from "./notifier-dialog";

export type FieldKey = Exclude<keyof Exporter, "name" | "kind" | "enabled">;

export interface ExporterField {
  key: FieldKey;
  // text, url, secret, number and select are one-line strings; template is a
  // multi-line string saved as typed; serviceAccountKey is the JSON key of a
  // Google service account; list is one string per line; pairs is a string map.
  type: "text" | "url" | "secret" | "number" | "select" | "template" | "serviceAccountKey" | "switch" | "list" | "pairs";
  required?: boolean;
  // Rarely changed: folded under "More options".
  advanced?: boolean;
  // The choices of a select.
  options?: string[];
  // What the relay proxy uses when the field is empty, or an example.
  placeholder?: string;
  // Only shown (and saved) when another field has this value.
  when?: { key: FieldKey; is: string };
}

const text = (key: FieldKey, placeholder?: string): ExporterField => ({ key, type: "text", placeholder });
const required = (key: FieldKey, placeholder?: string): ExporterField => ({ ...text(key, placeholder), required: true });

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

// Buffer settings, for the bulk kinds only: the others send each event at once.
const BUFFER: ExporterField[] = [
  { key: "flushInterval", type: "number", placeholder: "60000", advanced: true },
  { key: "maxEventInMemory", type: "number", placeholder: "100000", advanced: true },
];

interface ExporterKindDef {
  fields: ExporterField[];
  // The relay proxy buffers the events (the exporter IsBulk in go-feature-flag).
  bulk?: boolean;
  // At least one of these fields must be filled.
  anyOf?: FieldKey[];
  // Where the exporter sends to, shown in the list.
  target: (e: Exporter) => string | undefined;
}

const bucket = (e: Exporter) => (e.bucket && e.path ? `${e.bucket}/${e.path}` : e.bucket);

// In the order of the kind cards.
export const EXPORTER_KINDS: Record<ExporterKind, ExporterKindDef> = {
  s3: { fields: [required("bucket"), text("path"), ...FILES], bulk: true, target: bucket },
  googleStorage: { fields: [required("bucket"), text("path"), ...FILES], bulk: true, target: bucket },
  azureBlobStorage: {
    bulk: true,
    fields: [required("container"), required("accountName"), { key: "accountKey", type: "secret" }, text("path"), ...FILES],
    target: (e) => e.container,
  },
  bigquery: {
    bulk: true,
    fields: [
      required("projectId"),
      required("datasetId"),
      text("tableName", "feature_flag_evaluations"),
      { key: "googleCredentials", type: "serviceAccountKey" },
      { key: "autoMigrate", type: "switch" },
    ],
    target: (e) => (e.projectId && e.datasetId ? `${e.projectId}.${e.datasetId}` : undefined),
  },
  kafka: {
    fields: [required("topic"), { key: "addresses", type: "list", required: true, placeholder: "kafka-1:9092\nkafka-2:9092" }],
    target: (e) => e.topic,
  },
  kinesis: {
    fields: [text("streamName"), text("streamArn")],
    anyOf: ["streamName", "streamArn"],
    target: (e) => e.streamName || e.streamArn,
  },
  sqs: { fields: [{ key: "queueUrl", type: "url", required: true }], target: (e) => e.queueUrl },
  pubsub: { fields: [required("projectId"), required("topic")], target: (e) => e.topic },
  webhook: {
    bulk: true,
    fields: [
      { key: "endpointUrl", type: "url", required: true },
      { key: "secret", type: "secret" },
      { key: "headers", type: "pairs" },
      { key: "meta", type: "pairs" },
    ],
    target: (e) => e.endpointUrl,
  },
  opentelemetry: { fields: [text("tracerName", "go-feature-flag")], target: (e) => e.tracerName },
  file: { fields: [required("outputDir", "/var/log/goff"), ...FILES], bulk: true, target: (e) => e.outputDir },
  log: {
    fields: [text("logFormat", '[{{ .FormattedDate}}] user="{{ .UserKey}}", flag="{{ .Key}}", value="{{ .Value}}"')],
    target: () => undefined,
  },
};

export const EXPORTER_KIND_ORDER = Object.keys(EXPORTER_KINDS) as ExporterKind[];

export const fieldsOf = (kind: ExporterKind): ExporterField[] => {
  const { fields, bulk } = EXPORTER_KINDS[kind];
  return [...fields, ...(bulk ? BUFFER : [])];
};

// The form's values: a Row[] for pairs, a boolean for switch, the input's
// string for everything else.
export type FieldValue = string | boolean | Row[];
export type FieldValues = Partial<Record<FieldKey, FieldValue>>;

const str = (v: FieldValue | undefined) => (typeof v === "string" ? v : "");
export const rows = (v: FieldValue | undefined) => (Array.isArray(v) ? v : []);
const lines = (v: FieldValue | undefined) =>
  str(v)
    .split("\n")
    .map((l) => l.trim())
    .filter(Boolean);

export const isShown = (f: ExporterField, values: FieldValues) => !f.when || values[f.when.key] === f.when.is;

export function toValues(e: Exporter): FieldValues {
  const values: FieldValues = {};
  for (const f of fieldsOf(e.kind)) {
    const v = e[f.key];
    if (f.type === "pairs") values[f.key] = toRows(v as Record<string, string> | undefined);
    else if (f.type === "switch") values[f.key] = v === true;
    else if (f.type === "list") values[f.key] = ((v as string[] | undefined) ?? []).join("\n");
    else values[f.key] = v === undefined ? "" : String(v);
  }
  return values;
}

// fromValues keeps the fields of the kind that are shown and filled, so an
// exporter never carries a leftover of another kind or format. The event type
// is not in the form: it comes with base, from the block the exporter is in.
export function fromValues(
  base: Pick<Exporter, "name" | "kind" | "enabled" | "eventType">,
  values: FieldValues,
): Exporter {
  const out: Record<string, unknown> = { name: base.name.trim(), kind: base.kind, enabled: base.enabled };
  if (base.eventType) out.eventType = base.eventType;
  for (const f of fieldsOf(base.kind)) {
    if (!isShown(f, values)) continue;
    const v = values[f.key];
    let value: unknown;
    if (f.type === "pairs") value = fromRows(rows(v));
    else if (f.type === "switch") value = v === true;
    else if (f.type === "list") value = lines(v);
    else if (f.type === "number") value = str(v).trim() === "" ? 0 : Number(str(v));
    // A template keeps its last line break and a secret its spaces.
    else if (f.type === "template" || f.type === "secret") value = str(v);
    else value = str(v).trim();
    const empty = !value || (typeof value === "object" && Object.keys(value).length === 0);
    if (!empty) out[f.key] = value;
  }
  return out as unknown as Exporter;
}

const GOOGLE_TOKEN_URI = "https://oauth2.googleapis.com/token";
const GOOGLE_UNIVERSE_DOMAIN = "googleapis.com";

// isServiceAccountKey mirrors the server's check on googleCredentials
// (exporterCheck.credentials in server/management/service/flagset_exporters.go,
// which explains it in full): the relay proxy hands the document to Google's
// library, and every other credential type (external_account,
// impersonated_service_account, authorized_user) tells it to read a file or
// call a URL named in the document, on the relay proxy's host. Only a service
// account key, using Google's own token endpoint and domain, is accepted. The
// server is the authority; this only explains a refusal before saving.
function isServiceAccountKey(s: string): boolean {
  let key: unknown;
  try {
    key = JSON.parse(s);
  } catch {
    return false;
  }
  if (typeof key !== "object" || key === null || Array.isArray(key)) return false;
  const { type, token_uri, universe_domain } = key as Record<string, unknown>;
  const googleOrUnset = (v: unknown, google: string) => v === undefined || v === "" || v === google;
  return (
    type === "service_account" &&
    googleOrUnset(token_uri, GOOGLE_TOKEN_URI) &&
    googleOrUnset(universe_domain, GOOGLE_UNIVERSE_DOMAIN)
  );
}

// fieldProblem says why a field stops the save, if it does.
export function fieldProblem(f: ExporterField, values: FieldValues): "required" | "invalid" | undefined {
  if (!isShown(f, values)) return undefined;
  const s = f.type === "list" ? lines(values[f.key]).join("\n") : str(values[f.key]).trim();
  if (s === "") return f.required ? "required" : undefined;
  if (f.type === "url" && !isHttpUrl(s)) return "invalid";
  if (f.type === "number" && !/^\d+$/.test(s)) return "invalid";
  if (f.type === "serviceAccountKey" && !isServiceAccountKey(s)) return "invalid";
  return undefined;
}

export function canSave(kind: ExporterKind, name: string, values: FieldValues): boolean {
  const { anyOf } = EXPORTER_KINDS[kind];
  return (
    name.trim() !== "" &&
    fieldsOf(kind).every((f) => !fieldProblem(f, values)) &&
    (!anyOf || anyOf.some((k) => str(values[k]).trim() !== ""))
  );
}
