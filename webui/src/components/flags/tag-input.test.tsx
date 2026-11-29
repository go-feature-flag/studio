import { afterEach, describe, expect, it, vi } from "vitest";
import { act, render, screen, fireEvent } from "@testing-library/react";
import { TagInput } from "./tag-input";

// Echo the key plus the tag, so each remove button keeps a distinct label.
vi.mock("@refinedev/core", () => ({
  useTranslate: () => (key: string, o?: { tag?: string }) =>
    o?.tag ? `${key} ${o.tag}` : key,
}));

// Controlled harness: TagInput is controlled, so re-render with the new value
// whenever onChange fires (mirrors how useFlagForm drives it).
function renderControlled(initial: string[] = [], suggestions: string[] = []) {
  const onChange = vi.fn();
  const utils = render(
    <TagInput value={initial} onChange={onChange} suggestions={suggestions} />,
  );
  // cmdk's Command.Input renders with role="combobox" (aria-autocomplete list).
  const input = () => screen.getByRole("combobox") as HTMLInputElement;
  return { onChange, input, ...utils };
}

describe("TagInput", () => {
  const commitTests: {
    name: string;
    initial: string[];
    draft: string;
    key: string;
    want: string[] | null;
    wantDraft?: string;
  }[] = [
    { name: "adds a trimmed tag on Enter", initial: [], draft: "  beta  ", key: "Enter", want: ["beta"] },
    { name: "adds a tag on comma", initial: ["beta"], draft: "prod", key: ",", want: ["beta", "prod"] },
    { name: "does not add a duplicate", initial: ["beta"], draft: "beta", key: "Enter", want: null },
    {
      name: "clears the draft without adding when a duplicate is committed with comma",
      initial: ["beta"],
      draft: "beta",
      key: ",",
      want: null,
      wantDraft: "",
    },
    { name: "ignores a comma on a blank draft", initial: [], draft: "   ", key: ",", want: null },
  ];

  for (const tt of commitTests) {
    it(tt.name, () => {
      const { onChange, input } = renderControlled(tt.initial);
      fireEvent.change(input(), { target: { value: tt.draft } });
      fireEvent.keyDown(input(), { key: tt.key });
      if (tt.want) expect(onChange).toHaveBeenCalledWith(tt.want);
      else expect(onChange).not.toHaveBeenCalled();
      if (tt.wantDraft !== undefined) expect(input().value).toBe(tt.wantDraft);
    });
  }

  it("removes the last tag on Backspace when the input is empty", () => {
    const { onChange, input } = renderControlled(["beta", "prod"]);
    fireEvent.keyDown(input(), { key: "Backspace" });
    expect(onChange).toHaveBeenCalledWith(["beta"]);
  });

  it("removes a tag via its × button", () => {
    const { onChange } = renderControlled(["beta", "prod"]);
    fireEvent.click(screen.getByLabelText("flag.removeTag beta"));
    expect(onChange).toHaveBeenCalledWith(["prod"]);
  });

  it("suggests existing tags (minus selected) and adds one on click", () => {
    const { onChange, input } = renderControlled(["beta"], ["beta", "prod", "canary"]);
    fireEvent.change(input(), { target: { value: "c" } });
    // "canary" matches "c"; "beta" is already selected and excluded.
    const option = screen.getByText("canary");
    fireEvent.click(option);
    expect(onChange).toHaveBeenCalledWith(["beta", "canary"]);
  });

  it("hides remove buttons when readOnly", () => {
    render(<TagInput value={["beta"]} onChange={vi.fn()} readOnly />);
    expect(screen.queryByLabelText("flag.removeTag beta")).not.toBeInTheDocument();
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
  });

  it("stops adding at the tag-count cap and shows a hint", () => {
    render(
      <TagInput value={["a", "b"]} onChange={vi.fn()} maxTags={2} />,
    );
    // At capacity: no input to type into, and the cap hint is shown.
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
    expect(screen.getByText("Maximum 2 tags reached")).toBeInTheDocument();
  });

  for (const key of ["Enter", ","]) {
    it(`does not add a tag longer than maxTagLength on ${key}, keeps the draft and shows a hint`, () => {
      const onChange = vi.fn();
      render(<TagInput value={[]} onChange={onChange} maxTagLength={3} />);
      const input = screen.getByRole("combobox") as HTMLInputElement;
      fireEvent.change(input, { target: { value: "abcd" } });
      fireEvent.keyDown(input, { key });
      expect(onChange).not.toHaveBeenCalled();
      expect(input.value).toBe("abcd");
      expect(
        screen.getByText("Tags can be at most 3 characters"),
      ).toBeInTheDocument();
    });
  }

  it("focuses the input when the tag area is clicked", () => {
    renderControlled(["beta"]);
    fireEvent.click(screen.getByText("beta"));
    expect(screen.getByRole("combobox")).toHaveFocus();
  });
});

describe("TagInput draft and dropdown lifecycle", () => {
  afterEach(() => vi.useRealTimers());

  const tests: {
    name: string;
    act: (input: HTMLInputElement) => void;
    wantOpen: boolean;
  }[] = [
    {
      name: "Escape closes the dropdown",
      act: (input) => fireEvent.keyDown(input, { key: "Escape" }),
      wantOpen: false,
    },
    {
      name: "blur closes the dropdown after a short delay",
      act: (input) => {
        fireEvent.blur(input);
        act(() => vi.advanceTimersByTime(120));
      },
      wantOpen: false,
    },
    {
      name: "a mousedown inside the dropdown cancels the pending close",
      act: (input) => {
        fireEvent.blur(input);
        fireEvent.mouseDown(screen.getByText("canary"));
        act(() => vi.advanceTimersByTime(120));
      },
      wantOpen: true,
    },
    {
      name: "a mousedown inside the dropdown with no pending close keeps it open",
      act: () => {
        fireEvent.mouseDown(screen.getByText("canary"));
        act(() => vi.advanceTimersByTime(120));
      },
      wantOpen: true,
    },
  ];

  for (const tt of tests) {
    it(tt.name, () => {
      vi.useFakeTimers();
      const { input } = renderControlled([], ["canary"]);
      fireEvent.focus(input());
      expect(screen.getByText("canary")).toBeInTheDocument();
      tt.act(input());
      expect(screen.queryByText("canary") !== null).toBe(tt.wantOpen);
    });
  }
});
