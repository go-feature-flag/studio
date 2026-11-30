// KeyValueRows edits a string map (HTTP headers, metadata) as a list of
// name/value rows. Rows keep blank and duplicate names while typing; fromRows
// drops the blank ones on save.

import { PlusIcon, XIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export type Row = { name: string; value: string };

export const toRows = (map: Record<string, string> | undefined): Row[] =>
  Object.entries(map ?? {}).map(([name, value]) => ({ name, value }));

export const fromRows = (rows: Row[]): Record<string, string> =>
  Object.fromEntries(rows.filter((r) => r.name.trim()).map((r) => [r.name.trim(), r.value]));

export function KeyValueRows({
  id,
  label,
  rows,
  onChange,
  labels,
}: {
  id: string;
  label: string;
  rows: Row[];
  onChange: (rows: Row[]) => void;
  // Accessible names of the two inputs and the two buttons.
  labels: { name: string; value: string; add: string; remove: string };
}) {
  const setRow = (i: number, patch: Partial<Row>) => onChange(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)));
  return (
    <div role="group" aria-labelledby={id} className="flex flex-col gap-2">
      <Label id={id}>{label}</Label>
      {rows.map((r, i) => (
        <div key={i} className="grid grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)_auto] items-center gap-2">
          <Input
            className="font-mono"
            aria-label={labels.name}
            value={r.name}
            onChange={(e) => setRow(i, { name: e.target.value })}
          />
          <Input
            className="font-mono"
            aria-label={labels.value}
            value={r.value}
            onChange={(e) => setRow(i, { value: e.target.value })}
          />
          <Button
            variant="ghost"
            size="icon"
            aria-label={labels.remove}
            onClick={() => onChange(rows.filter((_, j) => j !== i))}
          >
            <XIcon />
          </Button>
        </div>
      ))}
      <Button
        variant="ghost"
        size="sm"
        className="-ml-3 self-start"
        onClick={() => onChange([...rows, { name: "", value: "" }])}
      >
        <PlusIcon />
        {labels.add}
      </Button>
    </div>
  );
}
