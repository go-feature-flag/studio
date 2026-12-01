// The form of a relay proxy exporter or notifier, driven by its kind's
// definition (config/exporters.ts, config/notifiers.ts): the dialog renders its
// fields, and the same definition turns the form back into an item. It mirrors
// the server's validation (service/flagset_exporters.go, flagset_notifiers.go),
// which stays the authority.

import type { LucideIcon } from "lucide-react";
import { fromRows, toRows } from "./key-value-rows";
import type { Row } from "./key-value-rows";

export interface Item<K extends string = string> {
  name: string;
  kind: K;
  enabled: boolean;
}

export type FieldKey<T> = Exclude<keyof T, "name" | "kind" | "enabled"> & string;

export interface Field<T> {
  key: FieldKey<T>;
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
  when?: { key: FieldKey<T>; is: string };
}

export interface KindDef<T> {
  // The brand's logo (an image URL), or an icon for the generic kinds.
  logo: string | LucideIcon;
  fields: Field<T>[];
  // At least one of these fields must be filled.
  anyOf?: FieldKey<T>[];
  // Only offered for feature events (exporters).
  featureOnly?: boolean;
  // Where the item sends to, shown in the list.
  target: (item: T) => string | undefined;
}

// The form's values: a Row[] for pairs, a boolean for switch, the input's
// string for everything else.
export type FieldValue = string | boolean | Row[];
export type FieldValues<T> = Partial<Record<FieldKey<T>, FieldValue>>;

const str = (v: FieldValue | undefined) => (typeof v === "string" ? v : "");
export const rows = (v: FieldValue | undefined) => (Array.isArray(v) ? v : []);
const lines = (v: FieldValue | undefined) =>
  str(v)
    .split("\n")
    .map((l) => l.trim())
    .filter(Boolean);

export function isHttpUrl(v: string | undefined): boolean {
  try {
    const u = new URL((v ?? "").trim());
    return (u.protocol === "http:" || u.protocol === "https:") && u.host !== "";
  } catch {
    return false;
  }
}

export const isShown = <T>(f: Field<T>, values: FieldValues<T>) => !f.when || values[f.when.key] === f.when.is;

export function toValues<T>(def: KindDef<T>, item: T): FieldValues<T> {
  const values: FieldValues<T> = {};
  for (const f of def.fields) {
    const v = item[f.key] as unknown;
    if (f.type === "pairs") values[f.key] = toRows(v as Record<string, string> | undefined);
    else if (f.type === "switch") values[f.key] = v === true;
    else if (f.type === "list") values[f.key] = ((v as string[] | undefined) ?? []).join("\n");
    else values[f.key] = v === undefined ? "" : String(v);
  }
  return values;
}

// fromValues keeps the fields of the kind that are shown and filled, so an
// item never carries a leftover of another kind or format. An exporter's event
// type is not in the form: it comes with base, from the block it is in.
export function fromValues<T extends Item>(
  def: KindDef<T>,
  base: Item<T["kind"]> & { eventType?: string },
  values: FieldValues<T>,
): T {
  const out: Record<string, unknown> = { name: base.name.trim(), kind: base.kind, enabled: base.enabled };
  if (base.eventType) out.eventType = base.eventType;
  for (const f of def.fields) {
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
  return out as T;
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
export function fieldProblem<T>(f: Field<T>, values: FieldValues<T>): "required" | "invalid" | undefined {
  if (!isShown(f, values)) return undefined;
  const s = f.type === "list" ? lines(values[f.key]).join("\n") : str(values[f.key]).trim();
  if (s === "") return f.required ? "required" : undefined;
  if (f.type === "url" && !isHttpUrl(s)) return "invalid";
  if (f.type === "number" && !/^\d+$/.test(s)) return "invalid";
  if (f.type === "serviceAccountKey" && !isServiceAccountKey(s)) return "invalid";
  return undefined;
}

export function canSave<T>(def: KindDef<T>, name: string, values: FieldValues<T>): boolean {
  return (
    name.trim() !== "" &&
    def.fields.every((f) => !fieldProblem(f, values)) &&
    (!def.anyOf || def.anyOf.some((k) => str(values[k]).trim() !== ""))
  );
}
