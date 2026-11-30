// ItemDialog is the frame of the notifier and exporter dialogs: title, the
// kind's hint, the form passed as children, then remove (after a
// confirmation), cancel and save.

import { useState } from "react";
import type { ReactNode } from "react";
import { useTranslate } from "@refinedev/core";
import { Trash2Icon } from "lucide-react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

export function ItemDialog({
  resource,
  kind,
  name,
  isNew,
  saving,
  canSave,
  onSave,
  onRemove,
  onClose,
  children,
}: {
  // Names the translations (flagset.settings.<resource>).
  resource: "notifiers" | "exporters";
  kind: string;
  // The saved name of the item, quoted in the remove confirmation.
  name: string;
  isNew: boolean;
  saving: boolean;
  canSave: boolean;
  onSave: () => void;
  onRemove: () => void;
  onClose: () => void;
  children: ReactNode;
}) {
  const translate = useTranslate();
  const t = (key: string, options?: Record<string, unknown>) =>
    translate(`flagset.settings.${resource}.${key}`, options);
  const [confirmRemove, setConfirmRemove] = useState(false);

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{t(isNew ? "addTitle" : "editTitle", { kind: t(`${kind}.label`) })}</DialogTitle>
          <DialogDescription>{t(`${kind}.hint`)}</DialogDescription>
        </DialogHeader>

        {children}

        <DialogFooter className="items-center sm:justify-between">
          {!isNew ? (
            <Button
              variant="ghost"
              className="text-destructive hover:bg-destructive/10 hover:text-destructive sm:-ml-3"
              onClick={() => setConfirmRemove(true)}
              disabled={saving}
            >
              <Trash2Icon />
              {translate("common.remove")}
            </Button>
          ) : (
            <span />
          )}
          <div className="flex gap-2">
            <Button variant="outline" onClick={onClose}>
              {translate("common.cancel")}
            </Button>
            <Button onClick={onSave} disabled={!canSave || saving}>
              {isNew ? t("add") : t("save")}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>

      <AlertDialog open={confirmRemove} onOpenChange={setConfirmRemove}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("removeTitle")}</AlertDialogTitle>
            <AlertDialogDescription>{t("removeDesc", { name })}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{translate("common.cancel")}</AlertDialogCancel>
            <AlertDialogAction onClick={onRemove}>{translate("common.remove")}</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  );
}
