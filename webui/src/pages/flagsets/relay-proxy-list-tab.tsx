// RelayProxyListTab is the body of the Notifiers and Exporters tabs: one card
// per block (all notifiers; feature and tracking exporters), each with a
// button per kind to add an item, then its items, switched on and off in place
// and edited or removed through a dialog. Every change saves the whole list
// (PUT /flagsets/:id/<resource>), whichever block it comes from.

import { useEffect, useState } from "react";
import type { ReactNode } from "react";
import { useCustom, useCustomMutation, useTranslate } from "@refinedev/core";
import { toast } from "sonner";
import { InfoIcon, PencilIcon, PlusIcon, RotateCwIcon, Trash2Icon } from "lucide-react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { CodeChip } from "@/components/ui/code-chip";
import { EmptyState } from "@/components/ui/empty-state";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { API_URL } from "@/providers/constants";
import { errMessage } from "@/lib/errors";
import { cn } from "@/lib/utils";
import { KindDialog, KindLogo } from "./kind-dialog";
import type { Resource } from "./kind-dialog";
import type { Item, KindDef } from "./kind-form";
import { RemoveConfirm } from "./relay-proxy-item-dialog";

export interface ListBlock<T, K> {
  // Prefixes the block's translations (flagset.settings.<resource>.<key>.title,
  // ...); "" for a tab with a single block.
  key: string;
  kinds: K[];
  // The items of the list shown in this block.
  includes: (item: T) => boolean;
  // Set on an item added from this block.
  defaults?: Partial<T>;
}

// dialog: null when closed; index null when adding an item of `kind` from the
// block at `block`.
type DialogState<K> = { index: number; kind?: never; block?: never } | { index: null; kind: K; block: number } | null;

export function RelayProxyListTab<T extends Item<K>, K extends string>({
  flagsetId,
  canManage,
  resource,
  blocks,
  icon,
  kinds,
  missingTarget,
  onSaved,
}: {
  flagsetId: string;
  canManage: boolean;
  // Names the API path, the request body key and the translations
  // (flagset.settings.<resource>).
  resource: Resource;
  blocks: ListBlock<T, K>[];
  // Shown in the empty states.
  icon: ReactNode;
  // Logo, form and target of each kind (config/exporters.ts, config/notifiers.ts).
  kinds: Record<K, KindDef<T>>;
  // Warning shown instead when an item must have a target and has none.
  missingTarget?: string;
  // Changes reach relay proxies only on restart; the page says so.
  onSaved?: () => void;
}) {
  const translate = useTranslate();
  const t = (key: string, options?: Record<string, unknown>) =>
    translate(`flagset.settings.${resource}.${key}`, options);
  const url = `${API_URL}/flagsets/${flagsetId}/${resource}`;
  const { query } = useCustom<T[]>({
    url,
    method: "get",
    queryOptions: { queryKey: [`flagset-${resource}`, flagsetId] },
  });
  const items = Array.isArray(query.data?.data) ? query.data!.data : [];
  // Every save PUTs the whole list, so nothing is added until it has loaded:
  // adding to an empty stand-in would wipe the stored items.
  const failed = query.isError && !Array.isArray(query.data?.data);
  const ready = !query.isLoading && !failed;
  const { mutate, mutation } = useCustomMutation();
  // Writes wait for the saved list too: until the refetch is back, items is the
  // list before the last save, and PUTting it would undo that save.
  const busy = mutation.isPending || query.isFetching;
  const [dialog, setDialog] = useState<DialogState<K>>(null);
  // The row whose remove button was clicked; its name stays shown while the
  // confirmation closes.
  const [removing, setRemoving] = useState<{ index: number; name: string } | null>(null);
  // A refetch can drop the edited row (removed here or by another admin): its
  // editor closes rather than read a missing row, or later open on another one.
  const edited = dialog?.index != null ? items[dialog.index] : undefined;
  const rowGone = dialog?.index != null && !edited;
  useEffect(() => {
    if (rowGone) setDialog(null);
  }, [rowGone]);

  const save = (next: T[]) =>
    mutate(
      { url, method: "put", values: { [resource]: next }, successNotification: false, errorNotification: false },
      {
        onSuccess: () => {
          toast.success(t("saved"));
          onSaved?.();
          setDialog(null);
          query.refetch();
        },
        onError: (err) => toast.error(t("saveError"), { description: errMessage(err) }),
      },
    );

  const label = (k: K) => t(`${k}.label`);
  const defaultName = (kind: K) => {
    const same = items.filter((n) => n.kind === kind).length;
    return same ? `${label(kind)} ${same + 1}` : label(kind);
  };

  if (failed) {
    return (
      <Alert variant="destructive">
        <InfoIcon className="h-4 w-4" />
        <AlertDescription className="flex flex-wrap items-center justify-between gap-3">
          <span>{t("loadError")}</span>
          <Button variant="outline" size="sm" disabled={query.isFetching} onClick={() => query.refetch()}>
            <RotateCwIcon />
            {translate("common.retry")}
          </Button>
        </AlertDescription>
      </Alert>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {blocks.map((block, b) => {
        const bt = (key: string, options?: Record<string, unknown>) => t(block.key ? `${block.key}.${key}` : key, options);
        const kindsId = [resource, block.key, "kinds"].filter(Boolean).join("-");
        // Global indexes: the dialog and the saves work on the whole list.
        const shown = items.flatMap((n, i) => (block.includes(n) ? [{ n, i }] : []));
        const on = shown.filter(({ n }) => n.enabled).length;
        return (
          <Card key={block.key}>
            <CardHeader>
              <CardTitle>{bt("title")}</CardTitle>
              <CardDescription>{bt("subtitle")}</CardDescription>
              {shown.length > 0 && (
                <p className="text-xs font-medium text-muted-foreground">
                  {bt("summary", { count: shown.length, on, off: shown.length - on })}
                </p>
              )}
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
              {!canManage && b === 0 && (
                <Alert variant="warning">
                  <InfoIcon className="h-4 w-4" />
                  <AlertDescription>{t("readOnly")}</AlertDescription>
                </Alert>
              )}

              {canManage && (
                <section aria-labelledby={kindsId} className="flex flex-col gap-2">
                  <h3 id={kindsId} className="text-xs font-medium text-muted-foreground">
                    {bt("addHeading")}
                  </h3>
                  <div className="grid grid-cols-[repeat(auto-fill,minmax(14rem,1fr))] gap-2">
                    {block.kinds.map((k) => (
                      <Button
                        key={k}
                        variant="outline"
                        className="h-14 justify-start gap-3 px-3.5"
                        aria-label={bt("addKind", { kind: label(k) })}
                        disabled={!ready}
                        onClick={() => setDialog({ index: null, kind: k, block: b })}
                      >
                        <KindLogo logo={kinds[k].logo} className="size-6" />
                        <span className="min-w-0 flex-1 truncate text-left">{label(k)}</span>
                        <PlusIcon className="text-muted-foreground" />
                      </Button>
                    ))}
                  </div>
                </section>
              )}

              {query.isLoading ? (
                <div
                  className="flex flex-col gap-2"
                  role="status"
                  aria-busy="true"
                  aria-label={translate("common.loading")}
                >
                  <Skeleton className="h-16 w-full" />
                  <Skeleton className="h-16 w-full" />
                </div>
              ) : shown.length === 0 ? (
                <EmptyState variant="inline" className="flex flex-col items-center gap-3 py-10 text-sm">
                  {icon}
                  <div className="flex flex-col gap-1">
                    <span className="font-medium text-foreground">{bt("emptyTitle")}</span>
                    <span>{canManage ? bt("emptyDesc") : bt("emptyReadOnly")}</span>
                  </div>
                </EmptyState>
              ) : (
                <ul className="divide-y overflow-hidden rounded-lg border bg-background">
                  {shown.map(({ n, i }) => {
                    // A kind this Studio doesn't know gets the generic logo and no target.
                    const sendsTo = kinds[n.kind]?.target(n);
                    return (
                      <li key={i} className="flex items-center gap-3 py-3 pr-3 pl-4">
                        <span
                          className={cn(
                            "grid size-9 shrink-0 place-items-center rounded-md border bg-card",
                            !n.enabled && "opacity-55 grayscale",
                          )}
                        >
                          <KindLogo logo={kinds[n.kind]?.logo} className="size-5" />
                        </span>
                        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                          <div className="flex min-w-0 items-center gap-2">
                            <span className="truncate text-sm font-medium">{n.name}</span>
                            <Badge variant="secondary">{label(n.kind)}</Badge>
                          </div>
                          {sendsTo ? (
                            <CodeChip size="sm" className="max-w-full self-start truncate text-muted-foreground">
                              {sendsTo}
                            </CodeChip>
                          ) : (
                            missingTarget && <span className="text-xs text-warning">{missingTarget}</span>
                          )}
                        </div>
                        <span className="text-xs font-medium text-muted-foreground">
                          {n.enabled ? t("on") : t("off")}
                        </span>
                        <Switch
                          checked={n.enabled}
                          disabled={!canManage || busy}
                          aria-label={t("toggle", { name: n.name })}
                          onCheckedChange={(enabled) => save(items.map((x, j) => (j === i ? { ...x, enabled } : x)))}
                        />
                        {canManage && (
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-8 text-muted-foreground"
                            aria-label={t("edit", { name: n.name })}
                            disabled={busy}
                            onClick={() => setDialog({ index: i })}
                          >
                            <PencilIcon />
                          </Button>
                        )}
                        {canManage && (
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-8 text-muted-foreground hover:text-destructive"
                            aria-label={t("remove", { name: n.name })}
                            disabled={busy}
                            onClick={() => setRemoving({ index: i, name: n.name })}
                          >
                            <Trash2Icon />
                          </Button>
                        )}
                      </li>
                    );
                  })}
                </ul>
              )}
            </CardContent>
          </Card>
        );
      })}

      <RemoveConfirm
        resource={resource}
        name={removing?.name ?? ""}
        open={removing !== null}
        onOpenChange={(open) => !open && setRemoving(null)}
        onConfirm={() => removing && save(items.filter((_, j) => j !== removing.index))}
      />

      {dialog && !rowGone && (
        <KindDialog<T>
          resource={resource}
          def={kinds[dialog.index === null ? dialog.kind : edited!.kind]}
          isNew={dialog.index === null}
          initial={
            dialog.index === null
              ? ({
                  name: defaultName(dialog.kind),
                  kind: dialog.kind,
                  enabled: true,
                  ...blocks[dialog.block].defaults,
                } as T)
              : edited!
          }
          saving={busy}
          onClose={() => setDialog(null)}
          onRemove={() => save(items.filter((_, j) => j !== dialog.index))}
          onSave={(n) =>
            save(dialog.index === null ? [...items, n] : items.map((x, j) => (j === dialog.index ? n : x)))
          }
        />
      )}
    </div>
  );
}
