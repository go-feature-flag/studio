// ExportersTab: the flagset's relay proxy exporters (see RelayProxyListTab),
// in two blocks: feature events (flag evaluations) and tracking events (sent by
// the application). Both are one list on the server, told apart by eventType.

import { UploadIcon } from "lucide-react";
import type { Exporter, ExporterKind } from "@/types/api";
import { ExporterDialog, ExporterLogo } from "./exporter-dialog";
import { EXPORTER_KINDS, EXPORTER_KIND_ORDER } from "./exporter-kinds";
import { RelayProxyListTab } from "./relay-proxy-list-tab";
import type { ListBlock } from "./relay-proxy-list-tab";

const isTracking = (e: Exporter) => e.eventType === "tracking";

const BLOCKS: ListBlock<Exporter, ExporterKind>[] = [
  // An exporter without eventType gets the relay proxy's default: feature.
  { key: "feature", kinds: EXPORTER_KIND_ORDER, includes: (e) => !isTracking(e) },
  {
    key: "tracking",
    // The OpenTelemetry exporter drops everything but flag evaluations.
    kinds: EXPORTER_KIND_ORDER.filter((k) => k !== "opentelemetry"),
    includes: isTracking,
    defaults: { eventType: "tracking" },
  },
];

export function ExportersTab({
  flagsetId,
  canManage,
  onSaved,
}: {
  flagsetId: string;
  canManage: boolean;
  onSaved?: () => void;
}) {
  return (
    <RelayProxyListTab<Exporter, ExporterKind>
      resource="exporters"
      flagsetId={flagsetId}
      canManage={canManage}
      blocks={BLOCKS}
      icon={<UploadIcon className="size-5" />}
      Logo={ExporterLogo}
      Dialog={ExporterDialog}
      target={(e) => EXPORTER_KINDS[e.kind]?.target(e)}
      onSaved={onSaved}
    />
  );
}
