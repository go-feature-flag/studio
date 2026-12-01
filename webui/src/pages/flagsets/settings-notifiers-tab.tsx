// NotifiersTab: the flagset's relay proxy notifiers (see RelayProxyListTab).

import { useTranslate } from "@refinedev/core";
import { BellIcon } from "lucide-react";
import { NOTIFIER_KINDS } from "@/config/notifiers";
import type { Notifier, NotifierKind } from "@/types/api";
import { RelayProxyListTab } from "./relay-proxy-list-tab";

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
      blocks={[{ key: "", kinds: Object.keys(NOTIFIER_KINDS) as NotifierKind[], includes: () => true }]}
      icon={<BellIcon className="size-5" />}
      kinds={NOTIFIER_KINDS}
      missingTarget={t("flagset.settings.notifiers.noUrl")}
      onSaved={onSaved}
    />
  );
}
