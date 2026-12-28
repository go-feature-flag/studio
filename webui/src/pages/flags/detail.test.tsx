import { describe, it, expect, vi, beforeEach } from "vitest";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router";

// Shared, hoisted mock state the module mocks below read from.
const h = vi.hoisted(() => ({
  useCustomImpl: (() => ({})) as (args: { url: string }) => unknown,
  mutate: vi.fn(),
  copyToClipboard: vi.fn().mockResolvedValue(true),
  perms: { canEdit: false, role: undefined as string | undefined, admin: false },
  // Per-test overrides merged into the mocked useFlagForm() result.
  form: {} as Record<string, unknown>,
  toastSuccess: vi.fn(),
  toastError: vi.fn(),
}));

vi.mock("sonner", () => ({
  toast: { success: h.toastSuccess, error: h.toastError },
}));

vi.mock("@refinedev/core", async () => {
  const en = (await import("@/i18n/locales/en.json")).default as Record<
    string,
    unknown
  >;
  const resolve = (key: string): unknown =>
    key.split(".").reduce<unknown>(
      (o, p) => (o && typeof o === "object" ? (o as never)[p] : undefined),
      en,
    );
  const t = (key: string, params?: Record<string, unknown>) => {
    let s = resolve(key);
    if (typeof s !== "string") return key;
    if (params)
      for (const [k, v] of Object.entries(params))
        s = (s as string).replaceAll(`{{${k}}}`, String(v));
    return s as string;
  };
  return {
    useTranslate: () => t,
    useCustom: (args: { url: string }) => h.useCustomImpl(args),
    useCustomMutation: () => ({ mutate: h.mutate }),
    useOne: () => ({ result: undefined }),
  };
});

vi.mock("@/hooks/use-active-team", () => ({
  useActiveTeam: () => ({ activeTeamId: "team-1" }),
}));

vi.mock("@/hooks/use-recently-edited-flags", () => ({
  useInvalidateRecentlyEditedFlags: () => () => {},
}));

vi.mock("@/providers/access-control", () => ({
  canEditTeam: () => h.perms.canEdit,
  effectiveTeamRole: () => h.perms.role,
}));

vi.mock("@/lib/clipboard", () => ({
  copyToClipboard: (v: string) => h.copyToClipboard(v),
}));

// Keep the heavy editor internals out of these page-level tests.
vi.mock("@/components/flags/flag-form", async () => ({
  ...(await vi.importActual("@/components/flags/flag-form-schedule")),
  ...(await vi.importActual("@/components/flags/flag-form-hydration")),
  useFlagForm: () => ({
    isDirty: false,
    valid: true,
    variationNames: ["on", "off"],
    rules: [],
    setRules: vi.fn(),
    defaultOutcome: {},
    setDefaultOutcome: vi.fn(),
    schedule: [],
    setSchedule: vi.fn(),
    type: "boolean",
    variations: [],
    setVariations: vi.fn(),
    description: "",
    setDescription: vi.fn(),
    owner: "",
    setOwner: vi.fn(),
    tags: [],
    setTags: vi.fn(),
    customMetadata: {},
    setCustomMetadata: vi.fn(),
    buildPayload: vi.fn(),
    reset: vi.fn(),
    ...h.form,
  }),
  Field: ({
    label,
    children,
  }: {
    label: string;
    children: React.ReactNode;
  }) => (
    <div>
      <span>{label}</span>
      {children}
    </div>
  ),
  RulesEditor: ({ showTips }: { showTips?: boolean }) => (
    <div data-testid="rules-editor" data-show-tips={showTips} />
  ),
  ScheduleEditor: () => <div data-testid="schedule-editor" />,
  VariationsEditor: () => <div data-testid="variations-editor" />,
  TagInput: () => <div data-testid="tag-input" />,
  RESERVED_META_KEYS: new Set(["owner", "description", "flagType", "tags"]),
}));

vi.mock("@/components/refine-ui/views/list-view", () => ({
  ListView: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}));

import { FlagDetailPage } from "./detail";
import { DEFAULT_TESTING_CONTEXT } from "@/components/flags/evaluate-panel";

const FLAGSET = {
  id: "fs-1",
  name: "Checkout flagset",
  teamId: "team-1",
  description: "",
  apiKeyCount: 0,
  createdAt: "2024-01-01T00:00:00Z",
  updatedAt: "2024-01-01T00:00:00Z",
};

function makeFlag(disabled = false) {
  return {
    id: "flag-1",
    flagsetId: "fs-1",
    name: "my-feature",
    disabled,
    currentVersion: 1,
    payload: {
      variations: { on: true, off: false },
      targeting: [],
      defaultRule: { variation: "off" },
      metadata: { owner: "alice", description: "A feature" },
    },
  };
}

const refetchFlag = vi.fn();

const V1 = {
  id: "v1",
  flagId: "flag-1",
  versionNumber: 1,
  payload: {},
  createdByName: "Jane Doe",
  createdAt: "2024-01-01T00:00:00Z",
};
const V2 = { ...V1, id: "v2", versionNumber: 2, createdByName: "Bob" };

function wireData(
  flag: ReturnType<typeof makeFlag> | undefined,
  isLoading = false,
  versions = [V1],
) {
  h.useCustomImpl = (args: { url: string }) => {
    if (args.url.endsWith("/tags")) return { query: { data: { data: ["beta"] } } };
    if (args.url.endsWith("/versions"))
      return {
        query: { data: { data: { data: versions } }, isLoading: false, refetch: vi.fn() },
      };
    if (args.url.includes("/flagsets/"))
      return { query: { data: { data: FLAGSET }, isLoading: false } };
    return {
      query: { data: flag && { data: flag }, isLoading, refetch: refetchFlag },
    };
  };
}

function renderPage() {
  return render(
    <MemoryRouter initialEntries={["/flags/flag-1"]}>
      <Routes>
        <Route path="/flags/:id" element={<FlagDetailPage />} />
        <Route path="/flagsets/:id" element={<div>flagset page</div>} />
        <Route path="/flags" element={<div>flags list page</div>} />
      </Routes>
    </MemoryRouter>,
  );
}

async function openSettingsTab(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole("button", { name: "Settings" }));
}

beforeEach(() => {
  h.mutate.mockReset();
  h.form = {};
  refetchFlag.mockClear();
  h.toastSuccess.mockClear();
  h.toastError.mockClear();
  h.copyToClipboard.mockClear().mockResolvedValue(true);
  h.perms = { canEdit: false, role: undefined, admin: false };
  wireData(makeFlag(false));
});

describe("FlagDetailPage header", () => {
  it("renders the flag name and a flagset badge, and copies the flag key", async () => {
    renderPage();
    expect(screen.getAllByText("my-feature").length).toBeGreaterThan(0);
    expect(screen.getByText("Checkout flagset")).toBeInTheDocument();
    // Enabled flag: no Disabled badge, and no 'View flagset' button any more.
    expect(screen.queryByText("Disabled")).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: /view flagset/i })).not.toBeInTheDocument();

    // Synchronous click (no hover) so the Radix Tooltip trigger doesn't
    // re-render and detach the node mid-interaction under parallel load.
    fireEvent.click(
      screen.getByRole("button", { name: "Copy Feature Flag Name" }),
    );
    await waitFor(() =>
      expect(h.copyToClipboard).toHaveBeenCalledWith("my-feature"),
    );
  });

  it("shows a Disabled badge when the flag is disabled", () => {
    wireData(makeFlag(true));
    renderPage();
    expect(screen.getByText("Disabled")).toBeInTheDocument();
  });
});

describe("FlagDetailPage settings tab", () => {
  it("links to the flagset configuration page and hides the Danger zone for read-only viewers", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await openSettingsTab(user);

    const link = screen.getByRole("link", { name: /Checkout flagset/ });
    expect(link).toHaveAttribute("href", "/flagsets/fs-1");
    expect(screen.queryByText("Danger zone")).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Disable flag" }),
    ).not.toBeInTheDocument();
  });

  const createdByTests = [
    { name: "the author of the first version", versions: [V2, V1], want: "Jane Doe" },
    { name: "a dash without any version", versions: [], want: "—" },
  ];
  for (const tt of createdByTests) {
    it(`shows ${tt.name} as a read-only 'Created by' field, next to an editable description`, async () => {
      const setDescription = vi.fn();
      h.form = { setDescription };
      h.perms = { canEdit: true, role: "editor", admin: true };
      wireData(makeFlag(false), false, tt.versions);
      const user = userEvent.setup({ pointerEventsCheck: 0 });
      renderPage();
      await openSettingsTab(user);

      const field = screen.getByText("Created by").parentElement as HTMLElement;
      expect(within(field).getByText(tt.want)).toBeInTheDocument();
      // No editable Owner input remains.
      expect(screen.queryByText("Owner")).not.toBeInTheDocument();

      const description = screen.getByText("Description").parentElement as HTMLElement;
      await user.type(within(description).getByRole("textbox"), "x");
      expect(setDescription).toHaveBeenCalledWith("x");
    });
  }
});

describe("FlagDetailPage danger zone", () => {
  beforeEach(() => {
    h.perms = { canEdit: true, role: "editor", admin: true };
  });

  it("lets an editor (non-admin) delete the flag", async () => {
    // Pure editor: not a team admin, but holds the editor role.
    h.perms = { canEdit: false, role: "editor", admin: false };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await openSettingsTab(user);

    expect(screen.getByText("Danger zone")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Delete flag" }),
    ).toBeInTheDocument();
  });
});

describe("FlagDetailPage targeting tab", () => {
  // The targeting tab is the default tab, so its content renders on mount.

  it("shows the editor with its tips to users who can edit, and no badge without rules", () => {
    h.perms = { canEdit: true, role: "editor", admin: true };
    // makeFlag() defaults to an empty targeting array (rulesCount === 0).
    renderPage();
    expect(screen.getByTestId("rules-editor")).toHaveAttribute("data-show-tips", "true");
    const tab = screen.getByRole("button", { name: /Targeting/ });
    expect(within(tab).queryByText("0")).not.toBeInTheDocument();
  });

  it("hides the editor for read-only viewers and shows a rules-count badge when rules exist", () => {
    // Default beforeEach perms are read-only.
    const flag = makeFlag(false);
    flag.payload.targeting = [
      { query: "a", variation: "on" },
      { query: "b", variation: "off" },
    ] as never;
    wireData(flag);
    renderPage();
    expect(screen.queryByTestId("rules-editor")).not.toBeInTheDocument();
    const tab = screen.getByRole("button", { name: /Targeting/ });
    expect(within(tab).getByText("2")).toBeInTheDocument();
  });
});

describe("FlagDetailPage schedule tab", () => {
  const withSchedule = () => {
    const flag = makeFlag(false);
    (flag.payload as Record<string, unknown>).scheduledRollout = [
      { date: "2999-01-01T00:00:00Z", disable: true },
      { date: "2999-02-01T00:00:00Z", defaultRule: { variation: "on" } },
    ];
    wireData(flag);
  };
  const openSchedule = (user: ReturnType<typeof userEvent.setup>) =>
    user.click(screen.getByRole("button", { name: /^Schedule/ }));

  it("shows a step-count badge when steps exist", () => {
    withSchedule();
    renderPage();
    const tab = screen.getByRole("button", { name: /^Schedule/ });
    expect(within(tab).getByText("2")).toBeInTheDocument();
  });

  it("shows the schedule editor to editors", async () => {
    h.perms = { canEdit: true, role: "editor", admin: true };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await openSchedule(user);
    expect(screen.getByTestId("schedule-editor")).toBeInTheDocument();
  });

  it("shows the read-only schedule to viewers", async () => {
    withSchedule();
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await openSchedule(user);
    expect(screen.queryByTestId("schedule-editor")).not.toBeInTheDocument();
    expect(screen.getByText("next")).toBeInTheDocument();
    expect(screen.getByText("scheduled")).toBeInTheDocument();
  });
});

describe("FlagDetailPage delete confirmation modal", () => {
  beforeEach(() => {
    h.perms = { canEdit: true, role: "editor", admin: true };
  });

  // Opens the Settings tab and the delete modal, returning the dialog element.
  async function openDeleteModal(user: ReturnType<typeof userEvent.setup>) {
    await openSettingsTab(user);
    await user.click(screen.getByRole("button", { name: "Delete flag" }));
    return screen.getByRole("alertdialog");
  }

  it("renders the flag name as an inline code block and requires an exact, case-sensitive match", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    const dialog = await openDeleteModal(user);

    expect(within(dialog).getByText("Delete flag?")).toBeInTheDocument();
    expect(
      within(dialog).getByText(/permanently removes the flag/i),
    ).toBeInTheDocument();
    expect(within(dialog).getByText("Type", { exact: false })).toBeInTheDocument();
    // The flag name is rendered inside a <code> element (markdown-style).
    expect(within(dialog).getByText("my-feature").tagName).toBe("CODE");

    const confirm = within(dialog).getByRole("button", { name: "Delete flag" });
    const input = within(dialog).getByRole("textbox");
    expect(confirm).toBeDisabled();

    // A different name stays disabled.
    await user.type(input, "wrong-name");
    expect(confirm).toBeDisabled();

    // Wrong case stays disabled.
    await user.clear(input);
    await user.type(input, "MY-FEATURE");
    expect(confirm).toBeDisabled();

    // Trailing whitespace stays disabled.
    await user.clear(input);
    await user.type(input, "my-feature ");
    expect(confirm).toBeDisabled();

    // Exact match enables it.
    await user.clear(input);
    await user.type(input, "my-feature");
    expect(confirm).toBeEnabled();
  });

  it("cancelling closes the modal without deleting and resets the typed confirmation", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    const dialog = await openDeleteModal(user);

    // Even after typing the correct name, Cancel must not trigger a delete.
    await user.type(within(dialog).getByRole("textbox"), "my-feature");
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() =>
      expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument(),
    );
    expect(h.mutate).not.toHaveBeenCalled();

    // Reopen: the input is cleared and the confirm button disabled again.
    await user.click(screen.getByRole("button", { name: "Delete flag" }));
    const reopened = screen.getByRole("alertdialog");
    expect(within(reopened).getByRole("textbox")).toHaveValue("");
    expect(
      within(reopened).getByRole("button", { name: "Delete flag" }),
    ).toBeDisabled();
  });
});

describe("FlagDetailPage left-menu navigation", () => {
  it("switches sections: marks the active button, unmounts the previous pane, keeps metadata mounted", async () => {
    // Targeting and Settings panes are conditionally rendered, so navigating
    // away removes the previous pane's content. The metadata editor is
    // uncontrolled and must survive section switches so in-progress rows
    // aren't discarded — it stays in the DOM behind `hidden` instead.
    h.perms = { canEdit: true, role: "editor", admin: true };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();

    const targeting = screen.getByRole("button", { name: /Targeting/ });
    const settings = screen.getByRole("button", { name: "Settings" });
    const metadataText = "Custom typed properties attached to this flag";

    // Targeting is active on mount: active gets the muted background + medium
    // weight; inactive buttons render muted-foreground text instead.
    expect(screen.getByTestId("rules-editor")).toBeInTheDocument();
    expect(targeting).toHaveClass("bg-muted", "font-medium");
    expect(targeting).toHaveAttribute("aria-current", "true");
    expect(settings).toHaveClass("text-muted-foreground");
    expect(settings).not.toHaveAttribute("aria-current");
    expect(screen.getByText(metadataText).closest(".hidden")).not.toBeNull();

    await user.click(settings);

    expect(screen.getByText("Danger zone")).toBeInTheDocument();
    expect(screen.queryByTestId("rules-editor")).not.toBeInTheDocument();
    expect(settings).toHaveClass("bg-muted", "font-medium");
    expect(settings).toHaveAttribute("aria-current", "true");
    expect(targeting).toHaveClass("text-muted-foreground");
    expect(targeting).not.toHaveAttribute("aria-current");
    expect(screen.getByText(metadataText)).toBeInTheDocument();
  });
});

describe("FlagDetailPage evaluate tab", () => {
  it("seeds the default context, keeps an edit across tabs and drops it when another flag loads", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    const { rerender } = renderPage(); // FLAGSET has no defaultTestingEvaluationContext → fallback
    await user.click(screen.getByRole("button", { name: "Evaluate" }));
    expect(screen.getByText("Test this flag")).toBeInTheDocument();
    const textarea = () => screen.getByRole("textbox") as HTMLTextAreaElement;
    expect(textarea().value).toBe(DEFAULT_TESTING_CONTEXT);

    fireEvent.change(textarea(), { target: { value: '{"targetingKey":"edited"}' } });
    await user.click(screen.getByRole("button", { name: "Settings" }));
    await user.click(screen.getByRole("button", { name: "Evaluate" }));
    expect(textarea().value).toBe('{"targetingKey":"edited"}');

    // The route component is reused across ids, so only the flag data changes.
    wireData({ ...makeFlag(false), id: "flag-2" });
    rerender(
      <MemoryRouter initialEntries={["/flags/flag-1"]}>
        <Routes>
          <Route path="/flags/:id" element={<FlagDetailPage />} />
        </Routes>
      </MemoryRouter>,
    );
    expect(textarea().value).toBe(DEFAULT_TESTING_CONTEXT);
  });

  it("seeds the context from the flagset's configured default when set", async () => {
    // Wire a flagset that has a configured default testing context.
    h.useCustomImpl = (args: { url: string }) => {
      if (args.url.endsWith("/versions"))
        return { query: { data: { data: { data: [] } }, isLoading: false } };
      if (args.url.includes("/flagsets/"))
        return {
          query: {
            data: {
              data: { ...FLAGSET, defaultTestingEvaluationContext: { targetingKey: "cfg-key" } },
            },
            isLoading: false,
          },
        };
      return {
        query: { data: { data: makeFlag(false) }, isLoading: false, refetch: vi.fn() },
      };
    };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await user.click(screen.getByRole("button", { name: "Evaluate" }));

    const ta = screen.getByRole("textbox") as HTMLTextAreaElement;
    expect(ta.value).toContain("cfg-key");
    expect(ta.value).not.toContain("thomas@gofeatureflag.org");
  });
});

describe("FlagDetailPage load states", () => {
  const tests = [
    { name: "shows a loading card", isLoading: true, want: "Loading..." },
    { name: "shows not found when the flag is missing", isLoading: false, want: "Flag not found." },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      wireData(undefined, tt.isLoading);
      renderPage();
      expect(screen.getByText(tt.want)).toBeInTheDocument();
      // The breadcrumb falls back to the route id.
      expect(screen.getByText("flag-1")).toBeInTheDocument();
      expect(screen.queryByRole("button", { name: "Settings" })).not.toBeInTheDocument();
    });
  }

  it("renders a flag whose payload has no metadata or targeting", () => {
    const flag = makeFlag(false);
    flag.payload = { variations: { on: true, off: false } } as never;
    wireData(flag);
    renderPage();
    expect(screen.queryByText(/alice/)).not.toBeInTheDocument();
    expect(screen.queryByText("A feature")).not.toBeInTheDocument();
    expect(screen.getByText("No targeting rules — every evaluation falls through to the default rule.")).toBeInTheDocument();
  });
});

describe("FlagDetailPage variations tab", () => {
  it("shows the variations editor to editors", async () => {
    h.perms = { canEdit: true, role: "editor", admin: true };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await user.click(screen.getByRole("button", { name: /Variations/ }));

    expect(screen.getByTestId("variations-editor")).toBeInTheDocument();
    expect(screen.getByText("Type can't be changed after creation")).toBeInTheDocument();
  });

  it("shows read-only variation values to viewers", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await user.click(screen.getByRole("button", { name: /Variations/ }));

    expect(screen.queryByTestId("variations-editor")).not.toBeInTheDocument();
    expect(screen.getByText("true")).toBeInTheDocument();
    expect(screen.getByText("false")).toBeInTheDocument();
  });
});

describe("FlagDetailPage history and code sample tabs", () => {
  it("shows the version timeline and the SDK code sample", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await user.click(screen.getByRole("button", { name: "History" }));
    expect(screen.getByText("Timeline")).toBeInTheDocument();
    expect(screen.getByText("v1 · changes")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Code sample" }));
    expect(screen.getByRole("radio", { name: "Python" })).toBeInTheDocument();
  });

  it("refreshes the flag after reverting to an older version", async () => {
    h.perms = { canEdit: true, role: "editor", admin: true };
    wireData({ ...makeFlag(false), currentVersion: 2 }, false, [V2, V1]);
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await user.click(screen.getByRole("button", { name: "History" }));
    await user.click(screen.getByRole("button", { name: "Revert" }));

    const [args, cbs] = h.mutate.mock.calls[0];
    expect(args.url).toMatch(/\/flags\/flag-1\/versions\/1\/rollback$/);
    act(() => cbs.onSuccess());
    expect(refetchFlag).toHaveBeenCalled();
  });
});

describe("FlagDetailPage save bar", () => {
  beforeEach(() => {
    h.perms = { canEdit: true, role: "editor", admin: true };
  });

  it("is hidden while the form is pristine, and for read-only viewers even when dirty", () => {
    const { unmount } = renderPage();
    expect(screen.queryByText("Unsaved changes")).not.toBeInTheDocument();
    unmount();

    h.perms = { canEdit: false, role: undefined, admin: false };
    h.form = { isDirty: true };
    renderPage();
    expect(screen.queryByText("Unsaved changes")).not.toBeInTheDocument();
  });

  it("saves the form as a new version with the trimmed comment", async () => {
    h.form = { isDirty: true, buildPayload: () => ({ variations: { a: 1 } }) };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();

    await user.type(screen.getByPlaceholderText("Describe this change (optional)"), "  tweak  ");
    await user.click(screen.getByRole("button", { name: "Save changes" }));

    expect(h.mutate).toHaveBeenCalledTimes(1);
    const [args, cbs] = h.mutate.mock.calls[0];
    expect(args.url).toMatch(/\/flags\/flag-1$/);
    expect(args.method).toBe("put");
    expect(args.values).toEqual({ comment: "tweak", payload: { variations: { a: 1 } } });
    expect(screen.getByRole("button", { name: "Save changes" })).toBeDisabled();

    act(() => cbs.onSuccess());
    expect(h.toastSuccess).toHaveBeenCalledWith("Flag saved");
    expect(refetchFlag).toHaveBeenCalled();
    expect(screen.getByPlaceholderText("Describe this change (optional)")).toHaveValue("");
  });

  it("reports a failed save, re-enables the button and discards the changes", async () => {
    const reset = vi.fn();
    h.form = { isDirty: true, reset };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await user.click(screen.getByRole("button", { name: "Save changes" }));

    act(() => h.mutate.mock.calls[0][1].onError(new Error("conflict")));
    expect(h.toastError).toHaveBeenCalledWith("Failed to save flag", { description: "conflict" });
    expect(refetchFlag).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Save changes" })).toBeEnabled();

    await user.click(screen.getByRole("button", { name: "Discard" }));
    expect(reset).toHaveBeenCalled();
  });

  it("blocks saving an invalid form, including Save & evaluate", async () => {
    h.form = { isDirty: true, valid: false };
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    expect(screen.getByRole("button", { name: "Save changes" })).toBeDisabled();
    expect(screen.getByText("Fix validation errors before saving.")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Evaluate" }));
    await user.click(screen.getByRole("button", { name: "Run evaluation" }));
    await user.click(screen.getByRole("button", { name: "Save & evaluate" }));
    expect(h.mutate).not.toHaveBeenCalled();
    expect(h.toastError).toHaveBeenCalledWith("Fix validation errors before saving.");
  });
});

describe("FlagDetailPage danger zone results", () => {
  beforeEach(() => {
    h.perms = { canEdit: true, role: "editor", admin: true };
  });

  async function confirmDisable(user: ReturnType<typeof userEvent.setup>, action = "Disable flag") {
    await openSettingsTab(user);
    // Toggling always asks for confirmation first.
    await user.click(screen.getByRole("button", { name: action }));
    expect(h.mutate).not.toHaveBeenCalled();
    const dialog = screen.getByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Confirm" }));
  }

  const toggleTests = [
    { name: "disabling", disabled: false, action: "Disable flag", other: "Enable flag", toast: "Flag disabled" },
    { name: "enabling", disabled: true, action: "Enable flag", other: "Disable flag", toast: "Flag enabled" },
  ];
  for (const tt of toggleTests) {
    it(`offers ${tt.action} and refreshes the flag after ${tt.name} it`, async () => {
      wireData(makeFlag(tt.disabled));
      const user = userEvent.setup({ pointerEventsCheck: 0 });
      renderPage();
      await openSettingsTab(user);
      expect(screen.getByText("Danger zone")).toBeInTheDocument();
      expect(screen.queryByRole("button", { name: tt.other })).not.toBeInTheDocument();
      await confirmDisable(user, tt.action);

      await waitFor(() => expect(h.mutate).toHaveBeenCalledTimes(1));
      expect(h.mutate.mock.calls[0][0].url).toMatch(/\/flags\/flag-1\/(disable|enable)$/);
      expect(h.mutate.mock.calls[0][0].values).toEqual({ disabled: !tt.disabled });
      act(() => h.mutate.mock.calls[0][1].onSuccess());
      expect(h.toastSuccess).toHaveBeenCalledWith(tt.toast);
      expect(refetchFlag).toHaveBeenCalled();
      await waitFor(() => expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument());
    });
  }

  it("reports a failed toggle", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await confirmDisable(user);

    act(() => h.mutate.mock.calls[0][1].onError(new Error("denied")));
    expect(h.toastError).toHaveBeenCalledWith("Failed to update flag", { description: "denied" });
    expect(refetchFlag).not.toHaveBeenCalled();
  });

  async function confirmDelete(user: ReturnType<typeof userEvent.setup>) {
    await openSettingsTab(user);
    await user.click(screen.getByRole("button", { name: "Delete flag" }));
    const dialog = screen.getByRole("alertdialog");
    await user.type(within(dialog).getByRole("textbox"), "my-feature");
    await user.click(within(dialog).getByRole("button", { name: "Delete flag" }));
  }

  it("deletes the flag and returns to the flags list", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await confirmDelete(user);

    await waitFor(() => expect(h.mutate).toHaveBeenCalledTimes(1));
    expect(h.mutate.mock.calls[0][0].url).toMatch(/\/flags\/flag-1$/);
    expect(h.mutate.mock.calls[0][0].method).toBe("delete");
    act(() => h.mutate.mock.calls[0][1].onSuccess());
    expect(h.toastSuccess).toHaveBeenCalledWith("Flag deleted");
    expect(await screen.findByText("flags list page")).toBeInTheDocument();
  });

  it("stays on the page when deleting fails", async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 });
    renderPage();
    await confirmDelete(user);

    act(() => h.mutate.mock.calls[0][1].onError(new Error("in use")));
    expect(h.toastError).toHaveBeenCalledWith("Failed to delete flag", { description: "in use" });
    await waitFor(() => expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument());
    expect(screen.queryByText("flags list page")).not.toBeInTheDocument();
  });
});
