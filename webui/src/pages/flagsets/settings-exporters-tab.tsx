// ExportersTab: the flagset's relay proxy exporters (see RelayProxyListTab),
// in two blocks: feature events (flag evaluations) and tracking events (sent by
// the application). Both are one list on the server, told apart by eventType.

import { useTranslate } from "@refinedev/core";
import { UploadIcon } from "lucide-react";
import type { Exporter, ExporterKind } from "@/types/api";
import { ExporterDialog, ExporterLogo } from "./exporter-dialog";
import { EXPORTER_KINDS, EXPORTER_KIND_ORDER } from "./exporter-kinds";
import { RelayProxyListTab } from "./relay-proxy-list-tab";
import type { ListBlock } from "./relay-proxy-list-tab";

const isTracking = (e: Exporter) => e.eventType === "tracking";

export function ExportersTab({
  flagsetId,
  canManage,
  onSaved,
}: {
  flagsetId: string;
  canManage: boolean;
  onSaved?: () => void;
}) {
  const t = useTranslate();
  const label = (k: ExporterKind) => t(`flagset.settings.exporters.${k}.label`);
  // The kind cards in the alphabetical order of their names, as read.
  const kinds = [...EXPORTER_KIND_ORDER].sort((a, b) => label(a).localeCompare(label(b)));
  const blocks: ListBlock<Exporter, ExporterKind>[] = [
    // An exporter without eventType gets the relay proxy's default: feature.
    { key: "feature", kinds, includes: (e) => !isTracking(e) },
    {
      key: "tracking",
      // The OpenTelemetry exporter drops everything but flag evaluations.
      kinds: kinds.filter((k) => k !== "opentelemetry"),
      includes: isTracking,
      defaults: { eventType: "tracking" },
    },
  ];
  return (
    <RelayProxyListTab<Exporter, ExporterKind>
      resource="exporters"
      flagsetId={flagsetId}
      canManage={canManage}
      blocks={blocks}
      icon={<UploadIcon className="size-5" />}
      Logo={ExporterLogo}
      Dialog={ExporterDialog}
      target={(e) => EXPORTER_KINDS[e.kind]?.target(e)}
      onSaved={onSaved}
    />
  );
}
