// ExporterDialog adds or edits one exporter of a flagset. The kind is chosen
// before it opens (the tab's kind cards) and decides the form, which is
// rendered from the kind's fields in exporter-kinds.ts.

import { useState } from "react";
import { useTranslate } from "@refinedev/core";
import { ChevronDownIcon, FolderIcon, ScrollTextIcon, WebhookIcon } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import azureLogo from "@/assets/exporters/azureBlobStorage.png";
import bigqueryLogo from "@/assets/exporters/bigquery.png";
import gcsLogo from "@/assets/exporters/googleStorage.png";
import kafkaLogo from "@/assets/exporters/kafka.png";
import kinesisLogo from "@/assets/exporters/kinesis.png";
import otelLogo from "@/assets/exporters/opentelemetry.png";
import pubsubLogo from "@/assets/exporters/pubsub.png";
import s3Logo from "@/assets/exporters/s3.png";
import sqsLogo from "@/assets/exporters/sqs.png";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { cn } from "@/lib/utils";
import type { Exporter, ExporterKind } from "@/types/api";
import { canSave, fieldProblem, fieldsOf, fromValues, isShown, toValues } from "./exporter-kinds";
import type { ExporterField, FieldKey, FieldValue, FieldValues } from "./exporter-kinds";
import { KeyValueRows } from "./key-value-rows";
import { ItemDialog } from "./relay-proxy-item-dialog";
import type { ItemDialogProps } from "./relay-proxy-list-tab";
import { Setting } from "./setting";

const LOGOS: Partial<Record<ExporterKind, string>> = {
  s3: s3Logo,
  googleStorage: gcsLogo,
  azureBlobStorage: azureLogo,
  bigquery: bigqueryLogo,
  kafka: kafkaLogo,
  kinesis: kinesisLogo,
  sqs: sqsLogo,
  pubsub: pubsubLogo,
  opentelemetry: otelLogo,
};
const ICONS: Partial<Record<ExporterKind, LucideIcon>> = { file: FolderIcon, log: ScrollTextIcon };

// ExporterLogo shows the brand's own logo; the generic kinds get an icon.
export function ExporterLogo({ kind, className }: { kind: ExporterKind; className?: string }) {
  const src = LOGOS[kind];
  if (src) return <img src={src} alt="" className={cn("object-contain", className)} />;
  const Icon = ICONS[kind] ?? WebhookIcon;
  return <Icon aria-hidden className={className} />;
}

const T = "flagset.settings.exporters";
// Radix Select has no empty value: this one stands for "leave it to the relay proxy".
const DEFAULT = "default";

export function ExporterDialog({ initial, isNew, saving, onSave, onRemove, onClose }: ItemDialogProps<Exporter>) {
  const t = useTranslate();
  const [name, setName] = useState(initial.name);
  const [values, setValues] = useState<FieldValues>(() => toValues(initial));
  const set = (key: FieldKey, value: FieldValue) => setValues((v) => ({ ...v, [key]: value }));

  const fields = fieldsOf(initial.kind).filter((f) => isShown(f, values));
  const advanced = fields.filter((f) => f.advanced);
  // Open from the start when the exporter already sets one of them.
  const [more, setMore] = useState(() => advanced.some((f) => initial[f.key] !== undefined));
  const field = (f: ExporterField) => (
    <ExporterFieldInput key={f.key} field={f} values={values} onChange={(v) => set(f.key, v)} />
  );

  return (
    <ItemDialog
      resource="exporters"
      kind={initial.kind}
      logo={<ExporterLogo kind={initial.kind} className="size-6" />}
      name={initial.name}
      isNew={isNew}
      saving={saving}
      canSave={canSave(initial.kind, name, values)}
      onSave={() => onSave(fromValues({ ...initial, name }, values))}
      onRemove={onRemove}
      onClose={onClose}
    >
      <div className="flex flex-col gap-4">
        <Setting id="exporter-name" label={t(`${T}.name`)} hint={t(`${T}.nameHint`)}>
          <Input
            id="exporter-name"
            aria-describedby="exporter-name-hint"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </Setting>
        {fields.filter((f) => !f.advanced).map(field)}

        {/* The kinds sending each event at once have no buffer settings, and some no other option. */}
        {advanced.length > 0 && (
          <Collapsible open={more} onOpenChange={setMore} className="group flex flex-col gap-4">
            <CollapsibleTrigger className="flex items-center gap-1.5 self-start text-sm font-medium text-muted-foreground hover:text-foreground">
              <ChevronDownIcon className="size-4 transition-transform duration-200 group-data-[state=open]:rotate-180" />
              {t(`${T}.moreOptions`)}
            </CollapsibleTrigger>
            <CollapsibleContent className="flex flex-col gap-4">{advanced.map(field)}</CollapsibleContent>
          </Collapsible>
        )}
      </div>
    </ItemDialog>
  );
}

function ExporterFieldInput({
  field: f,
  values,
  onChange,
}: {
  field: ExporterField;
  values: FieldValues;
  onChange: (v: FieldValue) => void;
}) {
  const t = useTranslate();
  const id = `exporter-${f.key}`;
  const value = values[f.key];
  const text = typeof value === "string" ? value : "";
  const tf = (key: string) => t(`${T}.fields.${f.key}.${key}`);
  const label = f.required || f.type === "switch" ? tf("label") : `${tf("label")} · ${t("common.optional")}`;

  if (f.type === "pairs") {
    return (
      <KeyValueRows
        id={id}
        label={label}
        rows={Array.isArray(value) ? value : []}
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
  const hint = invalid ? <span className="text-destructive">{t(`${T}.invalid.${f.type}`)}</span> : tf("hint");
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
          <SelectItem value={DEFAULT}>{t(`${T}.defaultOption`, { value: f.placeholder })}</SelectItem>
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
