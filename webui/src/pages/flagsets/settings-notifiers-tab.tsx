// NotifiersTab: the flagset's relay proxy notifiers (see RelayProxyListTab).

import { useTranslate } from "@refinedev/core";
import { BellIcon } from "lucide-react";
import type { Notifier, NotifierKind } from "@/types/api";
import { NotifierDialog, NotifierLogo } from "./notifier-dialog";
import { RelayProxyListTab } from "./relay-proxy-list-tab";

const NOTIFIER_KINDS: NotifierKind[] = ["slack", "discord", "microsoftteams", "webhook"];

export function NotifiersTab({
  flagsetId,
  canManage,
  onSaved,
}: {
  flagsetId: string;
  canManage: boolean;
  onSaved?: () => void;
}) {
  const t = useTranslate();
  return (
    <RelayProxyListTab<Notifier, NotifierKind>
      resource="notifiers"
      flagsetId={flagsetId}
      canManage={canManage}
      blocks={[{ key: "", kinds: NOTIFIER_KINDS, includes: () => true }]}
      icon={<BellIcon className="size-5" />}
      Logo={NotifierLogo}
      Dialog={NotifierDialog}
      target={(n) => (n.kind === "webhook" ? n.endpointUrl : n.webhookUrl)}
      missingTarget={t("flagset.settings.notifiers.noUrl")}
      onSaved={onSaved}
    />
  );
}
