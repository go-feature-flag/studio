// KindDialog adds or edits one exporter or notifier of a flagset. The kind is
// chosen before it opens (the tab's kind cards) and decides the form, which is
// rendered from the kind's fields (config/exporters.ts, config/notifiers.ts).

import { useState } from "react";
import { useTranslate } from "@refinedev/core";
import { ChevronDownIcon, WebhookIcon } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { cn } from "@/lib/utils";
import { canSave, fieldProblem, fromValues, isShown, rows, toValues } from "./kind-form";
import type { Field, FieldKey, FieldValue, FieldValues, Item, KindDef } from "./kind-form";
import { KeyValueRows } from "./key-value-rows";
import { ItemDialog } from "./relay-proxy-item-dialog";
import { Setting } from "./setting";

export type Resource = "notifiers" | "exporters";

// KindLogo shows the brand's own logo, or the generic kind's icon.
export function KindLogo({ logo = WebhookIcon, className }: { logo?: string | LucideIcon; className?: string }) {
  if (typeof logo === "string") return <img src={logo} alt="" className={cn("object-contain", className)} />;
  const Icon = logo;
  return <Icon aria-hidden className={className} />;
}

// Radix Select has no empty value: this one stands for "leave it to the relay proxy".
const DEFAULT = "default";

export function KindDialog<T extends Item>({
  resource,
  def,
  initial,
  isNew,
  saving,
  onSave,
  onRemove,
  onClose,
}: {
  // Names the translations (flagset.settings.<resource>) and the field ids.
  resource: Resource;
  def: KindDef<T>;
  // The item to edit, or the blank one to add when isNew.
  initial: T;
  isNew: boolean;
  saving: boolean;
  onSave: (item: T) => void;
  onRemove: () => void;
  onClose: () => void;
}) {
  const translate = useTranslate();
  const t = (key: string) => translate(`flagset.settings.${resource}.${key}`);
  const [name, setName] = useState(initial.name);
  const [values, setValues] = useState<FieldValues<T>>(() => toValues(def, initial));
  const set = (key: FieldKey<T>, value: FieldValue) => setValues((v) => ({ ...v, [key]: value }));

  const fields = def.fields.filter((f) => isShown(f, values));
  const advanced = fields.filter((f) => f.advanced);
  // Open from the start when the item already sets one of them.
  const [more, setMore] = useState(() => advanced.some((f) => initial[f.key] !== undefined));
  const field = (f: Field<T>) => (
    <FieldInput
      key={f.key}
      resource={resource}
      kind={initial.kind}
      field={f}
      values={values}
      onChange={(v) => set(f.key, v)}
    />
  );
  const nameId = `${resource}-name`;

  return (
    <ItemDialog
      resource={resource}
      kind={initial.kind}
      logo={<KindLogo logo={def.logo} className="size-6" />}
      name={initial.name}
      isNew={isNew}
      saving={saving}
      canSave={canSave(def, name, values)}
      onSave={() => onSave(fromValues(def, { ...initial, name }, values))}
      onRemove={onRemove}
      onClose={onClose}
    >
      <div className="flex flex-col gap-4">
        <Setting id={nameId} label={t("name")} hint={t("nameHint")}>
          <Input id={nameId} aria-describedby={`${nameId}-hint`} value={name} onChange={(e) => setName(e.target.value)} />
        </Setting>
        {fields.filter((f) => !f.advanced).map(field)}

        {/* The kinds sending each event at once have no buffer settings, and some no other option. */}
        {advanced.length > 0 && (
          <Collapsible open={more} onOpenChange={setMore} className="group flex flex-col gap-4">
            <CollapsibleTrigger className="flex items-center gap-1.5 self-start text-sm font-medium text-muted-foreground hover:text-foreground">
              <ChevronDownIcon className="size-4 transition-transform duration-200 group-data-[state=open]:rotate-180" />
              {t("moreOptions")}
            </CollapsibleTrigger>
            <CollapsibleContent className="flex flex-col gap-4">{advanced.map(field)}</CollapsibleContent>
          </Collapsible>
        )}
      </div>
    </ItemDialog>
  );
}

function FieldInput<T>({
  resource,
  kind,
  field: f,
  values,
  onChange,
}: {
  resource: Resource;
  kind: string;
  field: Field<T>;
  values: FieldValues<T>;
  onChange: (v: FieldValue) => void;
}) {
  const translate = useTranslate();
  const T = `flagset.settings.${resource}`;
  const id = `${resource}-${f.key}`;
  const value = values[f.key];
  const text = typeof value === "string" ? value : "";
  // A hint may name the kind, e.g. "Create an incoming webhook in Slack".
  const tf = (key: string) => translate(`${T}.fields.${f.key}.${key}`, { kind: translate(`${T}.${kind}.label`) });
  const label =
    f.required || f.type === "switch" ? tf("label") : `${tf("label")} · ${translate("common.optional")}`;

  if (f.type === "pairs") {
    return (
      <KeyValueRows
        id={id}
        label={label}
        rows={rows(value)}
        onChange={onChange}
        labels={{ name: tf("name"), value: tf("value"), add: tf("add"), remove: tf("remove") }}
      />
    );
  }
  if (f.type === "switch") {
    return (
      <Setting id={id} label={label} hint={tf("hint")} inline>
        <Switch id={id} aria-describedby={`${id}-hint`} checked={value === true} onCheckedChange={onChange} />
      </Setting>
    );
  }

  const invalid = fieldProblem(f, values) === "invalid";
  const hint = invalid ? <span className="text-destructive">{translate(`${T}.invalid.${f.type}`)}</span> : tf("hint");
  const common = {
    id,
    "aria-describedby": `${id}-hint`,
    "aria-invalid": invalid,
    "aria-required": f.required,
    placeholder: f.placeholder,
    value: text,
    onChange: (e: { target: { value: string } }) => onChange(e.target.value),
  };

  let control;
  if (f.type === "select") {
    control = (
      <Select value={text || DEFAULT} onValueChange={(v) => onChange(v === DEFAULT ? "" : v)}>
        <SelectTrigger id={id} aria-describedby={`${id}-hint`} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={DEFAULT}>{translate(`${T}.defaultOption`, { value: f.placeholder })}</SelectItem>
          {f.options?.map((o) => (
            <SelectItem key={o} value={o}>
              {o}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    );
  } else if (f.type === "template" || f.type === "serviceAccountKey" || f.type === "list") {
    control = <Textarea {...common} rows={f.type === "serviceAccountKey" ? 5 : 3} className="font-mono text-xs" />;
  } else {
    const types = { url: "url", secret: "password", number: "number" } as const;
    control = (
      <Input
        {...common}
        type={types[f.type as keyof typeof types] ?? "text"}
        min={f.type === "number" ? 0 : undefined}
        // Browsers ignore "off" on a password field and fill in the user's
        // saved Studio password, which would then be stored as this secret.
        // "new-password" stops that; password managers have their own opt-out.
        autoComplete={f.type === "secret" ? "new-password" : "off"}
        data-1p-ignore={f.type === "secret" || undefined}
        data-lpignore={f.type === "secret" ? "true" : undefined}
        className="font-mono"
      />
    );
  }
  return (
    <Setting id={id} label={label} hint={hint}>
      {control}
    </Setting>
  );
}
