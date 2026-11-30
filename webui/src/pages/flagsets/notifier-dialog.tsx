// NotifierDialog adds or edits one notifier of a flagset. The kind is chosen
// before it opens (the tab's kind cards); the parent saves the whole list.

import { useState } from "react";
import { useTranslate } from "@refinedev/core";
import { WebhookIcon } from "lucide-react";
import slackLogo from "@/assets/notifiers/slack.svg";
import discordLogo from "@/assets/notifiers/discord.svg";
import teamsLogo from "@/assets/notifiers/microsoftteams.svg";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";
import type { Notifier, NotifierKind } from "@/types/api";
import { KeyValueRows, fromRows, toRows } from "./key-value-rows";
import type { Row } from "./key-value-rows";
import { ItemDialog } from "./relay-proxy-item-dialog";
import type { ItemDialogProps } from "./relay-proxy-list-tab";
import { Setting } from "./setting";

const LOGOS: Partial<Record<NotifierKind, string>> = {
  slack: slackLogo,
  discord: discordLogo,
  microsoftteams: teamsLogo,
};

// NotifierLogo shows the brand's own logo; the generic webhook has none.
export function NotifierLogo({ kind, className }: { kind: NotifierKind; className?: string }) {
  const src = LOGOS[kind];
  if (!src) return <WebhookIcon aria-hidden className={className} />;
  return <img src={src} alt="" className={cn("object-contain", className)} />;
}

export function isHttpUrl(v: string | undefined): boolean {
  try {
    const u = new URL((v ?? "").trim());
    return (u.protocol === "http:" || u.protocol === "https:") && u.host !== "";
  } catch {
    return false;
  }
}

type Draft = { name: string; kind: NotifierKind; enabled: boolean; url: string; secret: string; headers: Row[] };

const toDraft = (n: Notifier): Draft => ({
  name: n.name,
  kind: n.kind,
  enabled: n.enabled,
  url: (n.kind === "webhook" ? n.endpointUrl : n.webhookUrl) ?? "",
  secret: n.secret ?? "",
  headers: toRows(n.headers),
});

function fromDraft(d: Draft): Notifier {
  const base = { name: d.name.trim(), kind: d.kind, enabled: d.enabled };
  if (d.kind !== "webhook") return { ...base, webhookUrl: d.url.trim() };
  const headers = fromRows(d.headers);
  return {
    ...base,
    endpointUrl: d.url.trim(),
    ...(d.secret ? { secret: d.secret } : {}),
    ...(Object.keys(headers).length ? { headers } : {}),
  };
}

export function NotifierDialog({ initial, isNew, saving, onSave, onRemove, onClose }: ItemDialogProps<Notifier>) {
  const [draft, setDraft] = useState<Draft>(() => toDraft(initial));
  const set = (patch: Partial<Draft>) => setDraft((d) => ({ ...d, ...patch }));

  const urlBad = draft.url.trim() !== "" && !isHttpUrl(draft.url);

  return (
    <ItemDialog
      resource="notifiers"
      kind={draft.kind}
      name={initial.name}
      isNew={isNew}
      saving={saving}
      canSave={draft.name.trim() !== "" && isHttpUrl(draft.url)}
      onSave={() => onSave(fromDraft(draft))}
      onRemove={onRemove}
      onClose={onClose}
    >
      <NotifierForm draft={draft} set={set} urlBad={urlBad} />
    </ItemDialog>
  );
}

function NotifierForm({
  draft,
  set,
  urlBad,
}: {
  draft: Draft;
  set: (patch: Partial<Draft>) => void;
  urlBad: boolean;
}) {
  const t = useTranslate();
  const webhook = draft.kind === "webhook";
  const optional = (label: string) => `${label} · ${t("common.optional")}`;

  let urlHint = t("flagset.settings.notifiers.webhookUrlHint", {
    kind: t(`flagset.settings.notifiers.${draft.kind}.label`),
  });
  if (webhook) urlHint = t("flagset.settings.notifiers.endpointUrlHint");

  return (
    <div className="flex flex-col gap-4">
      <Setting id="notifier-name" label={t("flagset.settings.notifiers.name")} hint={t("flagset.settings.notifiers.nameHint")}>
        <Input
          id="notifier-name"
          aria-describedby="notifier-name-hint"
          value={draft.name}
          onChange={(e) => set({ name: e.target.value })}
        />
      </Setting>

      <Setting
        id="notifier-url"
        label={t(`flagset.settings.notifiers.${webhook ? "endpointUrl" : "webhookUrl"}`)}
        hint={urlBad ? <span className="text-destructive">{t("flagset.settings.notifiers.urlInvalid")}</span> : urlHint}
      >
        <Input
          id="notifier-url"
          type="url"
          className="font-mono"
          value={draft.url}
          aria-invalid={urlBad}
          aria-describedby="notifier-url-hint"
          onChange={(e) => set({ url: e.target.value })}
        />
      </Setting>

      {webhook && (
        <>
          <Setting
            id="notifier-secret"
            label={optional(t("flagset.settings.notifiers.secret"))}
            hint={t("flagset.settings.notifiers.secretHint")}
          >
            <Input
              id="notifier-secret"
              type="password"
              // Not "off": browsers ignore it on a password field and fill in
              // the user's saved Studio password, which would become the secret.
              autoComplete="new-password"
              data-1p-ignore
              data-lpignore="true"
              className="font-mono"
              aria-describedby="notifier-secret-hint"
              placeholder={t("flagset.settings.notifiers.secretPlaceholder")}
              value={draft.secret}
              onChange={(e) => set({ secret: e.target.value })}
            />
          </Setting>

          <KeyValueRows
            id="notifier-headers"
            label={optional(t("flagset.settings.notifiers.headers"))}
            rows={draft.headers}
            onChange={(headers) => set({ headers })}
            labels={{
              name: t("flagset.settings.notifiers.headerName"),
              value: t("flagset.settings.notifiers.headerValue"),
              add: t("flagset.settings.notifiers.addHeader"),
              remove: t("flagset.settings.notifiers.removeHeader"),
            }}
          />
        </>
      )}
    </div>
  );
}
