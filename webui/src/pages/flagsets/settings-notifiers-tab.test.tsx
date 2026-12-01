import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Notifier } from "@/types/api";

const h = vi.hoisted(() => ({
  notifiers: [] as unknown,
  isLoading: false,
  isError: false,
  isPending: false,
  isFetching: false,
  url: "",
  refetch: vi.fn(),
  mutate: vi.fn(),
  toastSuccess: vi.fn(),
  toastError: vi.fn(),
}));

vi.mock("@refinedev/core", () => ({
  useTranslate: () => (key: string) => key,
  useCustom: (args: { url: string }) => {
    h.url = args.url;
    return {
      query: {
        // A failed first load has no data at all.
        data: h.isError ? undefined : { data: h.notifiers },
        isLoading: h.isLoading,
        isError: h.isError,
        isFetching: h.isFetching,
        refetch: h.refetch,
      },
    };
  },
  useCustomMutation: () => ({ mutate: h.mutate, mutation: { isPending: h.isPending } }),
}));
vi.mock("sonner", () => ({
  toast: {
    success: (...a: unknown[]) => h.toastSuccess(...a),
    error: (...a: unknown[]) => h.toastError(...a),
  },
}));

import { NotifiersTab } from "./settings-notifiers-tab";

const slack: Notifier = { name: "#flags", kind: "slack", enabled: true, webhookUrl: "https://hooks.slack.com/x" };
const hook: Notifier = {
  name: "Audit",
  kind: "webhook",
  enabled: false,
  endpointUrl: "https://audit.example/goff",
  secret: "s3cret",
  headers: { Authorization: "Bearer t" },
};
const user = () => userEvent.setup({ pointerEventsCheck: 0 });
const T = (k: string) => `flagset.settings.notifiers.${k}`;
// The PUT body of the n-th save.
const saved = (n = 0) => (h.mutate.mock.calls[n][0] as { values: { notifiers: Notifier[] } }).values.notifiers;

beforeEach(() => {
  h.notifiers = [];
  h.isLoading = false;
  h.isError = false;
  h.isPending = false;
  h.isFetching = false;
  h.refetch.mockReset();
  h.mutate.mockReset();
  h.toastSuccess.mockReset();
  h.toastError.mockReset();
});

describe("NotifiersTab list", () => {
  it("fetches the flagset's notifiers", () => {
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    expect(h.url).toMatch(/\/flagsets\/fs-1\/notifiers$/);
  });

  const states = [
    { name: "loading", setup: () => (h.isLoading = true), wantLoading: true },
    { name: "empty", setup: () => {}, wantLoading: false },
    { name: "non-array payload is empty", setup: () => (h.notifiers = null), wantLoading: false },
  ];
  for (const tt of states) {
    it(tt.name, () => {
      tt.setup();
      render(<NotifiersTab flagsetId="fs-1" canManage />);
      expect(screen.queryByLabelText("common.loading") !== null).toBe(tt.wantLoading);
      expect(screen.queryByText(T("emptyTitle")) !== null).toBe(!tt.wantLoading);
    });
  }

  // Every save PUTs the whole list: adding to a list that hasn't loaded would
  // wipe the stored notifiers.
  const unloaded = [
    { name: "while loading, the kind cards are disabled", setup: () => (h.isLoading = true), wantCards: 4 },
    { name: "a failed load shows an error instead of the kind cards", setup: () => (h.isError = true), wantCards: 0 },
  ];
  for (const tt of unloaded) {
    it(tt.name, () => {
      tt.setup();
      render(<NotifiersTab flagsetId="fs-1" canManage />);
      const cards = screen.queryAllByRole("button", { name: T("addKind") });
      expect(cards).toHaveLength(tt.wantCards);
      for (const c of cards) expect(c).toBeDisabled();
      expect(screen.queryByText(T("emptyTitle"))).not.toBeInTheDocument();
    });
  }

  it("a failed load can be retried", async () => {
    h.isError = true;
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    expect(screen.getByText(T("loadError"))).toBeInTheDocument();
    await user().click(screen.getByRole("button", { name: "common.retry" }));
    expect(h.refetch).toHaveBeenCalledOnce();
  });

  it("renders each notifier with its kind, target and state", () => {
    h.notifiers = [slack, hook, { name: "Room", kind: "microsoftteams", enabled: true }];
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    const rows = screen.getAllByRole("listitem");
    expect(within(rows[0]).getByText("#flags")).toBeInTheDocument();
    expect(within(rows[0]).getByText(T("slack.label"))).toBeInTheDocument();
    expect(within(rows[0]).getByText("https://hooks.slack.com/x")).toBeInTheDocument();
    expect(within(rows[0]).getByRole("switch")).toBeChecked();
    expect(within(rows[1]).getByText("https://audit.example/goff")).toBeInTheDocument();
    expect(within(rows[1]).getByRole("switch")).not.toBeChecked();
    expect(within(rows[2]).getByText(T("noUrl"))).toBeInTheDocument();
    expect(screen.getByText(T("summary"))).toBeInTheDocument();
  });
});

describe("NotifiersTab roles", () => {
  const tests = [
    { name: "admin manages notifiers", canManage: true },
    { name: "editor gets a read-only list", canManage: false },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      h.notifiers = [slack];
      render(<NotifiersTab flagsetId="fs-1" canManage={tt.canManage} />);
      expect(screen.queryAllByRole("button", { name: T("addKind") })).toHaveLength(tt.canManage ? 4 : 0);
      expect(screen.queryByRole("button", { name: T("edit") }) !== null).toBe(tt.canManage);
      expect(screen.queryByRole("button", { name: T("remove") }) !== null).toBe(tt.canManage);
      expect(screen.getByRole("switch").hasAttribute("disabled")).toBe(!tt.canManage);
      expect(screen.queryByText(T("readOnly")) !== null).toBe(!tt.canManage);
    });
  }

  const empty = [
    { name: "admin's empty state points at the kind cards", canManage: true, want: T("emptyDesc") },
    { name: "editor's empty state says an admin can add one", canManage: false, want: T("emptyReadOnly") },
  ];
  for (const tt of empty) {
    it(tt.name, () => {
      render(<NotifiersTab flagsetId="fs-1" canManage={tt.canManage} />);
      expect(screen.getByText(tt.want)).toBeInTheDocument();
    });
  }
});

describe("NotifiersTab saving", () => {
  it("a row's remove button removes the notifier once confirmed", async () => {
    h.notifiers = [slack, hook];
    const u = user();
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    const remove = () => screen.getAllByRole("button", { name: T("remove") })[0];
    await u.click(remove());
    const confirm = screen.getByRole("alertdialog");
    expect(within(confirm).getByText(T("removeTitle"))).toBeInTheDocument();
    await u.click(within(confirm).getByRole("button", { name: "common.cancel" }));
    expect(h.mutate).not.toHaveBeenCalled();
    await u.click(remove());
    await u.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "common.remove" }));
    expect(saved()).toEqual([hook]);
  });

  // A write PUTs the list as shown: until the saved list is back, it would
  // undo the previous save (a removed notifier coming back).
  const busy: { name: string; setup: () => void }[] = [
    { name: "a save in progress", setup: () => (h.isPending = true) },
    { name: "the list refetching after a save", setup: () => (h.isFetching = true) },
  ];
  for (const tt of busy) {
    it(`the switches, edit and remove buttons wait for ${tt.name}`, () => {
      h.notifiers = [slack];
      tt.setup();
      render(<NotifiersTab flagsetId="fs-1" canManage />);
      expect(screen.getByRole("button", { name: T("remove") })).toBeDisabled();
      expect(screen.getByRole("button", { name: T("edit") })).toBeDisabled();
      expect(screen.getByRole("switch")).toBeDisabled();
    });
  }

  it("switching a notifier saves the list with it flipped", async () => {
    h.notifiers = [slack, hook];
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    await user().click(screen.getAllByRole("switch")[1]);
    expect(h.mutate.mock.calls[0][0]).toMatchObject({ method: "put", url: expect.stringMatching(/\/notifiers$/) });
    expect(saved()).toEqual([slack, { ...hook, enabled: true }]);
  });

  const outcomes = [
    { name: "success toasts and refetches", ok: true },
    { name: "failure toasts the error", ok: false },
  ];
  for (const tt of outcomes) {
    it(tt.name, async () => {
      h.notifiers = [slack];
      h.mutate.mockImplementation((_a, o: { onSuccess: () => void; onError: (e: Error) => void }) =>
        tt.ok ? o.onSuccess() : o.onError(new Error("boom")),
      );
      const onSaved = vi.fn();
      render(<NotifiersTab flagsetId="fs-1" canManage onSaved={onSaved} />);
      await user().click(screen.getByRole("switch"));
      if (tt.ok) {
        expect(h.toastSuccess).toHaveBeenCalledWith(T("saved"));
        expect(onSaved).toHaveBeenCalled();
        expect(h.refetch).toHaveBeenCalled();
      } else {
        expect(h.toastError).toHaveBeenCalledWith(T("saveError"), { description: "boom" });
        expect(onSaved).not.toHaveBeenCalled();
      }
    });
  }
});

describe("notifier dialog add", () => {
  // Kind cards come in order: slack, discord, microsoftteams, webhook.
  const addKind = async (u: ReturnType<typeof user>, i: number) => {
    await u.click(screen.getAllByRole("button", { name: T("addKind") })[i]);
    return screen.getByRole("dialog");
  };
  const pickSlack = (u: ReturnType<typeof user>) => addKind(u, 0);

  it("picks a kind, names it after the kind and appends it once the URL is valid", async () => {
    h.notifiers = [slack];
    const u = user();
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    const dialog = await pickSlack(u);
    expect(within(dialog).getByText(T("addTitle"))).toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: "common.remove" })).toBeNull();
    expect(within(dialog).getByLabelText(T("name"))).toHaveValue("flagset.settings.notifiers.slack.label 2");
    const add = within(dialog).getByRole("button", { name: T("add") });
    expect(add).toBeDisabled();

    const url = within(dialog).getByLabelText(T("fields.webhookUrl.label"));
    await u.type(url, "not a url");
    expect(within(dialog).getByText(T("invalid.url"))).toBeInTheDocument();
    expect(add).toBeDisabled();

    await u.clear(url);
    await u.type(url, " https://hooks.slack.com/new ");
    await u.click(add);
    expect(saved()).toEqual([
      slack,
      { name: "flagset.settings.notifiers.slack.label 2", kind: "slack", enabled: true, webhookUrl: "https://hooks.slack.com/new" },
    ]);
  });

  const closes = [
    { name: "cancel", close: (u: ReturnType<typeof user>, d: HTMLElement) => u.click(within(d).getByRole("button", { name: "common.cancel" })) },
    { name: "Escape", close: (u: ReturnType<typeof user>) => u.keyboard("{Escape}") },
  ];
  for (const tt of closes) {
    it(`${tt.name} closes without saving`, async () => {
      h.notifiers = [slack];
      const u = user();
      render(<NotifiersTab flagsetId="fs-1" canManage />);
      const dialog = await pickSlack(u);
      await tt.close(u, dialog);
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(h.mutate).not.toHaveBeenCalled();
    });
  }

  it("adds a webhook with a secret and its non-blank headers", async () => {
    const u = user();
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    const dialog = await addKind(u, 3);
    await u.type(within(dialog).getByLabelText(T("fields.endpointUrl.label")), "https://x.example/hook");
    const secret = within(dialog).getByLabelText(new RegExp(T("fields.secret.label")));
    // The browser must not fill in the user's saved Studio password.
    expect(secret).toHaveAttribute("autocomplete", "new-password");
    await u.type(secret, "k");
    await u.click(within(dialog).getByRole("button", { name: T("fields.headers.add") }));
    await u.click(within(dialog).getByRole("button", { name: T("fields.headers.add") }));
    await u.type(within(dialog).getAllByLabelText(T("fields.headers.name"))[0], "X-Team");
    await u.type(within(dialog).getAllByLabelText(T("fields.headers.value"))[0], "web");
    await u.click(within(dialog).getByRole("button", { name: T("add") }));
    expect(saved()).toEqual([
      {
        name: T("webhook.label"),
        kind: "webhook",
        enabled: true,
        endpointUrl: "https://x.example/hook",
        secret: "k",
        headers: { "X-Team": "web" },
      },
    ]);
  });

  it("adds a webhook without a secret or headers, leaving both out", async () => {
    const u = user();
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    const dialog = await addKind(u, 3);
    await u.type(within(dialog).getByLabelText(T("fields.endpointUrl.label")), "https://x.example/hook");
    await u.click(within(dialog).getByRole("button", { name: T("add") }));
    expect(saved()).toEqual([
      { name: T("webhook.label"), kind: "webhook", enabled: true, endpointUrl: "https://x.example/hook" },
    ]);
  });
});

describe("notifier dialog edit", () => {
  const openEdit = async (u: ReturnType<typeof user>, row: number) => {
    render(<NotifiersTab flagsetId="fs-1" canManage />);
    await u.click(screen.getAllByRole("button", { name: T("edit") })[row]);
    return screen.getByRole("dialog");
  };

  it("prefills the webhook and saves it in place", async () => {
    h.notifiers = [slack, hook];
    const u = user();
    const dialog = await openEdit(u, 1);
    expect(within(dialog).getByLabelText(T("fields.endpointUrl.label"))).toHaveValue("https://audit.example/goff");
    expect(within(dialog).getAllByLabelText(T("fields.headers.name"))[0]).toHaveValue("Authorization");
    await u.click(within(dialog).getByRole("button", { name: T("fields.headers.remove") }));
    await u.click(within(dialog).getByRole("button", { name: T("save") }));
    expect(saved()).toEqual([slack, { name: "Audit", kind: "webhook", enabled: false, endpointUrl: "https://audit.example/goff", secret: "s3cret" }]);
  });

  it("closes the editor when a refetch drops its row", async () => {
    h.notifiers = [slack, hook];
    const u = user();
    const { rerender } = render(<NotifiersTab flagsetId="fs-1" canManage />);
    await u.click(screen.getAllByRole("button", { name: T("edit") })[1]);
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    // Removed meanwhile, here or by another admin.
    h.notifiers = [slack];
    rerender(<NotifiersTab flagsetId="fs-1" canManage />);
    expect(screen.queryByRole("dialog")).toBeNull();
    // Back to two rows: the closed editor doesn't reopen on another one.
    h.notifiers = [slack, hook];
    rerender(<NotifiersTab flagsetId="fs-1" canManage />);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("removes only once confirmed", async () => {
    h.notifiers = [slack, hook];
    const u = user();
    const dialog = await openEdit(u, 0);
    await u.click(within(dialog).getByRole("button", { name: "common.remove" }));
    const confirm = screen.getByRole("alertdialog");
    expect(within(confirm).getByText(T("removeTitle"))).toBeInTheDocument();
    expect(h.mutate).not.toHaveBeenCalled();
    await u.click(within(confirm).getByRole("button", { name: "common.cancel" }));
    expect(h.mutate).not.toHaveBeenCalled();
    await u.click(within(dialog).getByRole("button", { name: "common.remove" }));
    await u.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "common.remove" }));
    expect(saved()).toEqual([hook]);
  });

  it("can't save without a name", async () => {
    h.notifiers = [slack];
    const u = user();
    const dialog = await openEdit(u, 0);
    await u.clear(within(dialog).getByLabelText(T("name")));
    expect(within(dialog).getByRole("button", { name: T("save") })).toBeDisabled();
  });
});
