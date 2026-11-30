import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

// Shared, hoisted mock state the module mocks below read from.
const h = vi.hoisted(() => ({
  mutate: vi.fn(),
  toastError: vi.fn(),
  toastSuccess: vi.fn(),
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
  const t = (key: string) => {
    const s = resolve(key);
    return typeof s === "string" ? s : key;
  };
  return {
    useTranslate: () => t,
    useCustomMutation: () => ({ mutate: h.mutate }),
  };
});

vi.mock("sonner", () => ({
  toast: {
    success: (...a: unknown[]) => h.toastSuccess(...a),
    error: (...a: unknown[]) => h.toastError(...a),
  },
}));

import { EvaluatePanel, DEFAULT_TESTING_CONTEXT } from "./evaluate-panel";

type Result = {
  value: unknown;
  variationType: string;
  reason: string;
  failed: boolean;
  trackEvents: boolean;
  cacheable: boolean;
  errorCode?: string;
  errorDetails?: string;
  flagType?: string;
  version?: string;
};

// A passing evaluation result with sensible defaults; override per test.
const ok = (over: Partial<Result> = {}): Result => ({
  value: true,
  variationType: "on",
  reason: "TARGETING_MATCH",
  failed: false,
  trackEvents: true,
  cacheable: true,
  ...over,
});

// Render with defaults; override individual props per test.
function renderPanel(over: Partial<Parameters<typeof EvaluatePanel>[0]> = {}) {
  const saveAndThen = vi.fn();
  render(
    <EvaluatePanel
      flagId="flag-1"
      isDirty={false}
      saving={false}
      saveAndThen={saveAndThen}
      defaultContext={'{\n  "targetingKey": "u1",\n  "email": "a@b.co"\n}'}
      {...over}
    />,
  );
  return { saveAndThen };
}

const runButton = () =>
  screen.getByRole("button", { name: /Run evaluation/i });

beforeEach(() => {
  h.mutate.mockReset();
  h.toastError.mockReset();
  h.toastSuccess.mockReset();
});

describe("EvaluatePanel", () => {
  it("seeds the context textarea from defaultContext and reports edits through onContextChange", () => {
    const onContextChange = vi.fn();
    renderPanel({ defaultContext: DEFAULT_TESTING_CONTEXT, onContextChange });
    const ta = screen.getByRole("textbox") as HTMLTextAreaElement;
    expect(ta.value).toBe(DEFAULT_TESTING_CONTEXT);
    expect(ta.value).toContain("thomas@gofeatureflag.org");

    fireEvent.change(ta, { target: { value: '{"a":1}' } });
    expect(onContextChange).toHaveBeenCalledWith('{"a":1}');
  });

  const payloadTests: {
    name: string;
    defaultContext?: string;
    wantContext: { targetingKey: string; attributes: Record<string, unknown> };
  }[] = [
    {
      name: "splits the JSON into targetingKey + attributes",
      wantContext: { targetingKey: "u1", attributes: { email: "a@b.co" } },
    },
    {
      name: "defaults a missing targetingKey to an empty string",
      defaultContext: '{"email":"a@b.co"}',
      wantContext: { targetingKey: "", attributes: { email: "a@b.co" } },
    },
  ];

  for (const tt of payloadTests) {
    it(`${tt.name} and posts to the evaluate endpoint`, () => {
      renderPanel(tt.defaultContext ? { defaultContext: tt.defaultContext } : {});
      fireEvent.click(runButton());

      expect(h.mutate).toHaveBeenCalledTimes(1);
      const [opts] = h.mutate.mock.calls[0];
      expect(opts.method).toBe("post");
      expect(opts.url).toMatch(/\/flags\/flag-1\/evaluate$/);
      expect(opts.values).toEqual({ evaluationContext: tt.wantContext });
    });
  }

  it("renders value, variation, reason, flagType and version on a successful evaluation", () => {
    h.mutate.mockImplementation((_opts, cbs) =>
      cbs.onSuccess({
        data: ok({
          value: "blue",
          variationType: "variantA",
          reason: "DEFAULT",
          flagType: "boolean",
          version: "7",
        }),
      }),
    );
    renderPanel();
    fireEvent.click(runButton());

    expect(screen.getByText("blue")).toBeTruthy();
    expect(screen.getByText(/Variation: variantA/)).toBeTruthy();
    expect(screen.getByText(/Reason: DEFAULT/)).toBeTruthy();
    expect(screen.getByText(/Type:/)).toBeTruthy();
    expect(screen.getByText("boolean")).toBeTruthy();
    expect(screen.getByText("7")).toBeTruthy();
  });

  it("pretty-prints an object value as JSON", () => {
    h.mutate.mockImplementation((_opts, cbs) =>
      cbs.onSuccess({ data: ok({ value: { a: 1 }, flagType: "json" }) }),
    );
    renderPanel();
    fireEvent.click(runButton());

    // JSON.stringify(value, null, 2) keeps the key on its own indented line.
    // The value renders in a highlighted CodeBlock, which splits it into tokens.
    expect(document.querySelector("pre code")?.textContent).toContain('"a": 1');
  });

  it("renders a falsy boolean value verbatim (the common boolean-flag result)", () => {
    h.mutate.mockImplementation((_opts, cbs) =>
      cbs.onSuccess({ data: ok({ value: false, trackEvents: false, cacheable: false }) }),
    );
    renderPanel();
    fireEvent.click(runButton());

    // value pre + trackEvents + cacheable all render "false" → at least one node.
    expect(screen.getAllByText("false").length).toBeGreaterThan(0);
  });

  it("shows the failure panel with error code and details when the result failed", () => {
    h.mutate.mockImplementation((_opts, cbs) =>
      cbs.onSuccess({
        data: ok({ failed: true, errorCode: "FLAG_NOT_FOUND", errorDetails: "no such flag" }),
      }),
    );
    renderPanel();
    fireEvent.click(runButton());

    expect(screen.getByText("Evaluation failed")).toBeTruthy();
    expect(screen.getByText("FLAG_NOT_FOUND")).toBeTruthy();
    expect(screen.getByText("no such flag")).toBeTruthy();
  });

  it("toasts an error when the mutation fails", () => {
    h.mutate.mockImplementation((_opts, cbs) => cbs.onError(new Error("boom")));
    renderPanel();
    fireEvent.click(runButton());

    expect(h.toastError).toHaveBeenCalledTimes(1);
  });

  for (const defaultContext of ["{ not json", "[1, 2, 3]"]) {
    it(`blocks a non-object JSON context (${defaultContext}) until the user edits it`, () => {
      renderPanel({ defaultContext });
      fireEvent.click(runButton());

      expect(h.mutate).not.toHaveBeenCalled();
      expect(screen.getByText("Enter a valid JSON object.")).toBeTruthy();

      fireEvent.change(screen.getByRole("textbox"), {
        target: { value: '{"targetingKey":"x"}' },
      });
      expect(screen.queryByText("Enter a valid JSON object.")).toBeNull();
    });
  }

  const dirtyTests: { button: string; wantSave: number; wantEvaluate: number }[] = [
    { button: "Evaluate saved version", wantSave: 0, wantEvaluate: 1 },
    { button: "Save & evaluate", wantSave: 1, wantEvaluate: 0 },
  ];

  for (const tt of dirtyTests) {
    it(`when dirty, Run asks first; '${tt.button}' resolves it`, async () => {
      const user = userEvent.setup();
      const { saveAndThen } = renderPanel({ isDirty: true });

      await user.click(runButton());
      expect(h.mutate).not.toHaveBeenCalled();
      expect(await screen.findByText("You have unsaved changes")).toBeTruthy();

      await user.click(await screen.findByRole("button", { name: tt.button }));
      expect(saveAndThen).toHaveBeenCalledTimes(tt.wantSave);
      expect(h.mutate).toHaveBeenCalledTimes(tt.wantEvaluate);
      if (tt.wantSave) {
        // The callback handed to saveAndThen is the evaluate function.
        expect(typeof saveAndThen.mock.calls[0][0]).toBe("function");
      }
    });
  }

  it("disables the Run button while saving", () => {
    renderPanel({ saving: true });
    expect(runButton()).toBeDisabled();
  });
});
