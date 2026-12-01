// The list itself (loading, roles, switch, toasts) is RelayProxyListTab,
// covered by settings-notifiers-tab.test.tsx; this file covers what is specific
// to exporters: the feature and tracking blocks, the kinds, their targets and
// the dialog's generated form.

import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Exporter } from "@/types/api";

const h = vi.hoisted(() => ({
  exporters: [] as unknown,
  url: "",
  refetch: vi.fn(),
  mutate: vi.fn(),
}));

vi.mock("@refinedev/core", () => ({
  useTranslate: () => (key: string) => key,
  useCustom: (args: { url: string }) => {
    h.url = args.url;
    return { query: { data: { data: h.exporters }, isLoading: false, refetch: h.refetch } };
  },
  useCustomMutation: () => ({ mutate: h.mutate, mutation: { isPending: false } }),
}));
vi.mock("sonner", () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

import { ExportersTab } from "./settings-exporters-tab";

const lake: Exporter = { name: "Lake", kind: "s3", enabled: true, bucket: "evaluations", path: "goff", format: "parquet" };
const hook: Exporter = {
  name: "Collector",
  kind: "webhook",
  enabled: false,
  endpointUrl: "https://collector.example/goff",
  headers: { Authorization: "Bearer t" },
};
const logs: Exporter = { name: "Logs", kind: "log", enabled: true };
const purchases: Exporter = {
  name: "Purchases",
  kind: "kafka",
  enabled: true,
  eventType: "tracking",
  topic: "purchases",
  addresses: ["kafka:9092"],
};
const user = () => userEvent.setup({ pointerEventsCheck: 0 });
const T = (k: string) => `flagset.settings.exporters.${k}`;
const F = (key: string, part = "label") => T(`fields.${key}.${part}`);
// Optional fields carry the "optional" suffix in their label.
const optional = (key: string) => new RegExp(`^${F(key).replaceAll(".", "\\.")} · common\\.optional$`);
// The PUT body of the first save.
const saved = () => (h.mutate.mock.calls[0][0] as { values: { exporters: Exporter[] } }).values.exporters;

// The card of each block: the one titled after the block.
const block = (events: "feature" | "tracking") =>
  screen.getByText(T(`${events}.title`)).closest<HTMLElement>("[data-slot=card]")!;
const kindCards = (events: "feature" | "tracking") =>
  within(block(events)).queryAllByRole("button", { name: T(`${events}.addKind`) });

// Opens the dialog adding an exporter of the kind from a block.
const add = async (u: ReturnType<typeof user>, kind: string, events: "feature" | "tracking" = "feature") => {
  render(<ExportersTab flagsetId="fs-1" canManage />);
  const card = kindCards(events).find((c) => within(c).queryByText(T(`${kind}.label`)));
  await u.click(card!);
  return screen.getByRole("dialog");
};

beforeEach(() => {
  h.exporters = [];
  h.refetch.mockReset();
  h.mutate.mockReset();
});

describe("ExportersTab", () => {
  it("splits the exporters between the feature and the tracking blocks, kinds sorted by name", () => {
    h.exporters = [lake, purchases, logs, { ...hook, eventType: "feature" }];
    render(<ExportersTab flagsetId="fs-1" canManage />);
    const names = (events: "feature" | "tracking") =>
      within(block(events))
        .queryAllByRole("listitem")
        .map((li) => li.querySelector(".font-medium")?.textContent);
    expect(names("feature")).toEqual(["Lake", "Logs", "Collector"]);
    expect(names("tracking")).toEqual(["Purchases"]);
    // Every kind exports feature events; OpenTelemetry drops tracking ones.
    expect(kindCards("feature")).toHaveLength(12);
    expect(kindCards("tracking")).toHaveLength(11);
    expect(within(block("tracking")).queryByText(T("opentelemetry.label"))).toBeNull();
    // Both blocks offer the kinds in the alphabetical order of their names.
    for (const events of ["feature", "tracking"] as const) {
      const labels = kindCards(events).map((c) => c.textContent);
      expect(labels).toEqual([...labels].sort((a, b) => a!.localeCompare(b!)));
    }
  });

  it("explains each block, and an empty one says what to add there", () => {
    h.exporters = [lake];
    render(<ExportersTab flagsetId="fs-1" canManage />);
    for (const events of ["feature", "tracking"] as const) {
      expect(within(block(events)).getByText(T(`${events}.subtitle`))).toBeInTheDocument();
    }
    expect(within(block("feature")).queryByText(T("feature.emptyTitle"))).toBeNull();
    expect(within(block("tracking")).getByText(T("tracking.emptyTitle"))).toBeInTheDocument();
  });

  it("lists the flagset's exporters with their target", () => {
    h.exporters = [lake, hook, logs];
    render(<ExportersTab flagsetId="fs-1" canManage />);
    expect(h.url).toMatch(/\/flagsets\/fs-1\/exporters$/);
    const rows = screen.getAllByRole("listitem");
    expect(within(rows[0]).getByText("evaluations/goff")).toBeInTheDocument();
    expect(within(rows[0]).getByText(T("s3.label"))).toBeInTheDocument();
    expect(within(rows[1]).getByText("https://collector.example/goff")).toBeInTheDocument();
    expect(within(rows[1]).getByRole("switch")).not.toBeChecked();
    // A log exporter has no target, and that is not a warning.
    expect(within(rows[2]).getByText("Logs")).toBeInTheDocument();
  });

  it("switching an exporter saves the whole list, both blocks, with it flipped", async () => {
    h.exporters = [purchases, lake, hook];
    render(<ExportersTab flagsetId="fs-1" canManage />);
    await user().click(within(block("feature")).getAllByRole("switch")[1]);
    expect(h.mutate.mock.calls[0][0]).toMatchObject({ method: "put", url: expect.stringMatching(/\/exporters$/) });
    expect(saved()).toEqual([purchases, lake, { ...hook, enabled: true }]);
  });
});

describe("exporter dialog add", () => {
  it("s3: can't be added before its bucket is filled, and saves only what was filled, renamed", async () => {
    h.exporters = [lake];
    const u = user();
    const dialog = await add(u, "s3");
    expect(within(dialog).getByText(T("addTitle"))).toBeInTheDocument();
    // The kind's logo sits next to the title.
    expect(within(dialog).getByText(T("addTitle")).parentElement!.querySelector("img")).toHaveAttribute(
      "src",
      expect.stringContaining("s3"),
    );
    expect(within(dialog).getByLabelText(T("name"))).toHaveValue("flagset.settings.exporters.s3.label 2");
    const addBtn = within(dialog).getByRole("button", { name: T("add") });
    expect(addBtn).toBeDisabled();
    // The file options are folded away until asked for.
    expect(within(dialog).queryByLabelText(optional("filename"))).toBeNull();

    await u.type(within(dialog).getByLabelText(F("bucket")), " evaluations ");
    await u.clear(within(dialog).getByLabelText(T("name")));
    await u.type(within(dialog).getByLabelText(T("name")), " Archive ");
    await u.click(addBtn);
    expect(saved()).toEqual([lake, { name: "Archive", kind: "s3", enabled: true, bucket: "evaluations" }]);
  });

  it("file: the CSV line shows up once the format is CSV", async () => {
    const u = user();
    const dialog = await add(u, "file");
    await u.type(within(dialog).getByLabelText(F("outputDir")), "/data");
    await u.click(within(dialog).getByRole("button", { name: T("moreOptions") }));
    expect(within(dialog).queryByLabelText(optional("csvTemplate"))).toBeNull();

    await u.click(within(dialog).getByRole("combobox", { name: optional("format") }));
    await u.click(screen.getByRole("option", { name: "csv" }));
    await u.type(within(dialog).getByLabelText(optional("csvTemplate")), "{{{{ .Key}};{{{{ .Value}}{Enter}");
    await u.type(within(dialog).getByLabelText(optional("flushInterval")), "500");
    await u.click(within(dialog).getByRole("button", { name: T("add") }));
    expect(saved()).toEqual([
      {
        name: T("file.label"),
        kind: "file",
        enabled: true,
        outputDir: "/data",
        format: "csv",
        csvTemplate: "{{ .Key}};{{ .Value}}\n",
        flushInterval: 500,
      },
    ]);
  });

  it("webhook: flags a bad URL, then saves the secret, headers and metadata", async () => {
    const u = user();
    const dialog = await add(u, "webhook");
    const url = within(dialog).getByLabelText(F("endpointUrl"));
    await u.type(url, "collector");
    expect(within(dialog).getByText(T("invalid.url"))).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: T("add") })).toBeDisabled();

    await u.clear(url);
    await u.type(url, "https://x.example/goff");
    const secret = within(dialog).getByLabelText(optional("secret"));
    // The browser must not fill in the user's saved Studio password; other fields keep "off".
    expect(secret).toHaveAttribute("autocomplete", "new-password");
    expect(url).toHaveAttribute("autocomplete", "off");
    await u.type(secret, "k");
    await u.click(within(dialog).getByRole("button", { name: F("headers", "add") }));
    await u.type(within(dialog).getByLabelText(F("headers", "name")), "X-Team");
    await u.type(within(dialog).getByLabelText(F("headers", "value")), "web");
    await u.click(within(dialog).getByRole("button", { name: F("meta", "add") }));
    await u.type(within(dialog).getByLabelText(F("meta", "name")), "env");
    await u.type(within(dialog).getByLabelText(F("meta", "value")), "prod");
    await u.click(within(dialog).getByRole("button", { name: T("add") }));
    expect(saved()).toEqual([
      {
        name: T("webhook.label"),
        kind: "webhook",
        enabled: true,
        endpointUrl: "https://x.example/goff",
        secret: "k",
        headers: { "X-Team": "web" },
        meta: { env: "prod" },
      },
    ]);
  });

  it("bigquery: refuses anything but a service account key, and saves the switch", async () => {
    const u = user();
    const dialog = await add(u, "bigquery");
    await u.type(within(dialog).getByLabelText(F("projectId")), "my-project");
    await u.type(within(dialog).getByLabelText(F("datasetId")), "goff");
    const credentials = within(dialog).getByLabelText(optional("googleCredentials"));
    await u.click(credentials);
    await u.paste('{"type":"external_account","credential_source":{"file":"/etc/passwd"}}');
    expect(within(dialog).getByText(T("invalid.serviceAccountKey"))).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: T("add") })).toBeDisabled();

    await u.clear(credentials);
    await u.paste('{"type":"service_account","private_key":"k"}');
    await u.click(within(dialog).getByRole("switch", { name: F("autoMigrate") }));
    await u.click(within(dialog).getByRole("button", { name: T("add") }));
    expect(saved()).toEqual([
      {
        name: T("bigquery.label"),
        kind: "bigquery",
        enabled: true,
        projectId: "my-project",
        datasetId: "goff",
        googleCredentials: '{"type":"service_account","private_key":"k"}',
        autoMigrate: true,
      },
    ]);
  });

  it("an exporter added from the tracking block exports tracking events", async () => {
    h.exporters = [lake];
    const u = user();
    const dialog = await add(u, "s3", "tracking");
    await u.type(within(dialog).getByLabelText(F("bucket")), "purchases");
    await u.click(within(dialog).getByRole("button", { name: T("add") }));
    expect(saved()).toEqual([
      lake,
      { name: "flagset.settings.exporters.s3.label 2", kind: "s3", enabled: true, eventType: "tracking", bucket: "purchases" },
    ]);
  });

  // Options are folded under "More options": file options and buffer settings.
  // The kinds sending each event at once have neither, so nothing to fold.
  const moreOptions = [
    ...(["file", "s3", "googleStorage", "azureBlobStorage", "webhook", "bigquery"] as const).map((kind) => ({ kind, want: true })),
    ...(["log", "kinesis", "sqs", "kafka", "pubsub", "opentelemetry"] as const).map((kind) => ({ kind, want: false })),
  ];
  for (const tt of moreOptions) {
    it(`${tt.kind}: ${tt.want ? "folds its options" : "has no More options"}`, async () => {
      const dialog = await add(user(), tt.kind);
      expect(within(dialog).queryByRole("button", { name: T("moreOptions") }) !== null).toBe(tt.want);
    });
  }

  it("kafka: takes one broker per line", async () => {
    const u = user();
    const dialog = await add(u, "kafka");
    await u.type(within(dialog).getByLabelText(F("topic")), "evaluations");
    await u.type(within(dialog).getByLabelText(F("addresses")), "kafka-1:9092{Enter}kafka-2:9092");
    await u.click(within(dialog).getByRole("button", { name: T("add") }));
    expect(saved()).toEqual([
      { name: T("kafka.label"), kind: "kafka", enabled: true, topic: "evaluations", addresses: ["kafka-1:9092", "kafka-2:9092"] },
    ]);
  });
});

describe("exporter dialog edit", () => {
  const openEdit = async (u: ReturnType<typeof user>, row: number) => {
    render(<ExportersTab flagsetId="fs-1" canManage />);
    await u.click(screen.getAllByRole("button", { name: T("edit") })[row]);
    return screen.getByRole("dialog");
  };

  it("prefills the exporter, with its options open, and saves it in place, back to the default format", async () => {
    h.exporters = [lake, hook];
    const u = user();
    const dialog = await openEdit(u, 0);
    expect(within(dialog).getByText(T("editTitle")).parentElement!.querySelector("img")).toHaveAttribute(
      "src",
      expect.stringContaining("s3"),
    );
    expect(within(dialog).getByLabelText(F("bucket"))).toHaveValue("evaluations");
    // The lake sets a format, so "More options" starts open.
    expect(within(dialog).getByRole("combobox", { name: optional("format") })).toHaveTextContent("parquet");
    const path = within(dialog).getByLabelText(optional("path"));
    await u.clear(path);
    await u.click(within(dialog).getByRole("combobox", { name: optional("format") }));
    await u.click(screen.getByRole("option", { name: T("defaultOption") }));
    await u.click(within(dialog).getByRole("button", { name: T("save") }));
    expect(saved()).toEqual([{ name: "Lake", kind: "s3", enabled: true, bucket: "evaluations" }, hook]);
  });

  it("editing a tracking exporter keeps it in the tracking block", async () => {
    h.exporters = [lake, purchases];
    const u = user();
    const dialog = await openEdit(u, 1);
    expect(within(dialog).queryByText(/eventType/)).toBeNull();
    await u.clear(within(dialog).getByLabelText(F("topic")));
    await u.type(within(dialog).getByLabelText(F("topic")), "orders");
    await u.click(within(dialog).getByRole("button", { name: T("save") }));
    expect(saved()).toEqual([lake, { ...purchases, topic: "orders" }]);
  });

  it("keeps a disabled exporter disabled and removes a header", async () => {
    h.exporters = [lake, hook];
    const u = user();
    const dialog = await openEdit(u, 1);
    expect(within(dialog).getByLabelText(F("headers", "name"))).toHaveValue("Authorization");
    await u.click(within(dialog).getByRole("button", { name: F("headers", "remove") }));
    await u.click(within(dialog).getByRole("button", { name: T("save") }));
    expect(saved()).toEqual([lake, { name: "Collector", kind: "webhook", enabled: false, endpointUrl: "https://collector.example/goff" }]);
  });

  it("removes only once confirmed", async () => {
    h.exporters = [lake, hook];
    const u = user();
    const dialog = await openEdit(u, 0);
    await u.click(within(dialog).getByRole("button", { name: "common.remove" }));
    expect(h.mutate).not.toHaveBeenCalled();
    await u.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "common.remove" }));
    expect(saved()).toEqual([hook]);
  });
});
