import { describe, expect, it } from "vitest";
import { useState } from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import { variationColor } from "./variation-colors";
import { diffLines } from "./diff";
import {
  inferFlagType,
  ruleOutcome,
  variationNames,
  formatVariationValue,
} from "./payload";
import { humanizeQuery } from "./rule-display";
import { DistributionBar } from "./distribution-bar";
import { VariationPill } from "./variation-pill";
import { VariationsEditor, type Tr, type Variation } from "./flag-form";

describe("variationColor", () => {
  it("maps negative-side keys to a neutral color", () => {
    expect(variationColor("off", 1)).toContain("muted-foreground");
    expect(variationColor("false", 3)).toContain("muted-foreground");
  });

  it("assigns a distinct oklch color per index that never repeats", () => {
    // Every non-neutral variation gets a generated full-spectrum color.
    expect(variationColor("on", 0)).toMatch(/^oklch\(/);
    // Deterministic: same index -> same color.
    expect(variationColor("on", 3)).toBe(variationColor("whatever", 3));
    // Adjacent indices differ.
    expect(variationColor("a", 0)).not.toBe(variationColor("b", 1));
    // No repeat at the old 5-entry wrap point.
    expect(variationColor("v1", 0)).not.toBe(variationColor("v6", 5));
    // Distinct across a realistic range of variations.
    const colors = Array.from({ length: 12 }, (_, i) =>
      variationColor(`v${i}`, i),
    );
    expect(new Set(colors).size).toBe(colors.length);
  });
});

describe("inferFlagType", () => {
  it("derives the type from variation values", () => {
    expect(inferFlagType({ variations: { on: true, off: false } })).toBe(
      "boolean",
    );
    expect(inferFlagType({ variations: { a: "x", b: "y" } })).toBe("string");
    expect(inferFlagType({ variations: { a: 1, b: 2 } })).toBe("int");
    expect(inferFlagType({ variations: { a: 1.5, b: 2 } })).toBe("float");
    expect(inferFlagType({ variations: { a: { k: 1 } } })).toBe("json");
    expect(inferFlagType(undefined)).toBe("unknown");
  });
});

describe("ruleOutcome", () => {
  it("classifies single / percentage / progressive / none", () => {
    expect(ruleOutcome({ variation: "on" })).toEqual({
      kind: "single",
      variation: "on",
    });
    expect(ruleOutcome({ percentage: { on: 30, off: 70 } })).toEqual({
      kind: "percentage",
      percentages: { on: 30, off: 70 },
    });
    const prog = ruleOutcome({
      progressiveRollout: {
        initial: { variation: "off", percentage: 0 },
        end: { variation: "on", percentage: 100 },
      },
    });
    expect(prog).toEqual({
      kind: "progressive",
      from: 0,
      to: 100,
      initialVariation: "off",
      endVariation: "on",
      startDate: undefined,
      endDate: undefined,
    });
    expect(ruleOutcome({ progressiveRollout: {} })).toMatchObject({
      kind: "progressive",
      from: 0,
      to: 100,
    });
    expect(ruleOutcome(undefined)).toEqual({ kind: "none" });
    // A rule naming no outcome at all (e.g. a hand-edited payload).
    expect(ruleOutcome({ name: "r" })).toEqual({ kind: "none" });
  });
});

describe("variationNames / formatVariationValue", () => {
  it("returns names in declared order", () => {
    expect(variationNames({ variations: { on: true, off: false } })).toEqual([
      "on",
      "off",
    ]);
    expect(variationNames({})).toEqual([]);
  });
  it("formats values for display", () => {
    // A variation name the payload doesn't define has no value to show.
    expect(formatVariationValue(undefined)).toBe("");
    expect(formatVariationValue(null)).toBe("");
    expect(formatVariationValue("hello")).toBe("hello");
    expect(formatVariationValue(true)).toBe("true");
    expect(formatVariationValue({ a: 1 })).toBe('{"a":1}');
  });
});

describe("humanizeQuery", () => {
  it("renders json-logic as natural language and falls back to the raw string otherwise", () => {
    const q = JSON.stringify({ "==": [{ var: "email" }, "a@b.co"] });
    expect(humanizeQuery(q)).toContain("email");
    expect(humanizeQuery('email ew "@acme.co"')).toBe('email ew "@acme.co"');
    expect(humanizeQuery("")).toBe("");
  });
});

describe("diffLines", () => {
  it("marks added and removed lines", () => {
    const d = diffLines("a\nb\nc", "a\nx\nc");
    expect(d).toContainEqual({ type: "del", text: "b" });
    expect(d).toContainEqual({ type: "add", text: "x" });
    expect(d).toContainEqual({ type: "context", text: "a" });
  });
});

describe("flag atoms render", () => {
  const barTests: {
    name: string;
    variations: string[];
    percentages: Record<string, number>;
    wantWidths: string[];
    wantTitles: string[];
  }[] = [
    {
      // Sum is 60, not 100 — segments keep their raw widths so the unallocated
      // 40% shows the muted background instead of stretching to fill the bar.
      name: "one segment per non-zero variation, sized against a full 100% bar",
      variations: ["on", "off", "none"],
      percentages: { on: 40, off: 20, none: 0 },
      wantWidths: ["40%", "20%"],
      wantTitles: ["on · 40%", "off · 20%"],
    },
    {
      // Legacy/unnormalized data can sum > 100; widths stay the raw values
      // (shrink-0 + overflow-hidden clip the excess) rather than rescaling.
      name: "literal widths even when weights sum past 100",
      variations: ["on", "off"],
      percentages: { on: 80, off: 80 },
      wantWidths: ["80%", "80%"],
      wantTitles: ["on · 80%", "off · 80%"],
    },
    {
      name: "decimal weights in the segment tooltip without rounding",
      variations: ["on"],
      percentages: { on: 42.56 },
      wantWidths: ["42.56%"],
      wantTitles: ["on · 42.56%"],
    },
  ];
  for (const tt of barTests) {
    it(`distribution bar: ${tt.name}`, () => {
      const { container } = render(
        <DistributionBar variations={tt.variations} percentages={tt.percentages} />,
      );
      const segments = Array.from(container.firstElementChild!.children) as HTMLElement[];
      expect(segments.map((el) => el.style.width)).toEqual(tt.wantWidths);
      expect(segments.map((el) => el.title)).toEqual(tt.wantTitles);
      // shrink-0 keeps the widths literal so the bar stays a 0-100 scale.
      expect(segments.every((el) => el.className.includes("shrink-0"))).toBe(true);
    });
  }

  it("renders a variation pill with name and value", () => {
    const { getByText } = render(
      <VariationPill name="on" index={0} value="true" />,
    );
    expect(getByText("on")).toBeInTheDocument();
    expect(getByText("true")).toBeInTheDocument();
  });
});

describe("VariationsEditor (boolean)", () => {
  const t = ((key: string) => key) as unknown as Tr;

  it("locks boolean name and value fields and offers no add/remove", () => {
    const { container, queryByText } = render(
      <VariationsEditor
        t={t}
        type="boolean"
        variations={[
          { id: 1, name: "enabled", value: "true" },
          { id: 2, name: "disabled", value: "false" },
        ]}
        setVariations={() => {}}
      />,
    );
    // 2 name inputs + 2 value inputs, all read-only/disabled.
    const inputs = Array.from(container.querySelectorAll("input"));
    expect(inputs).toHaveLength(4);
    expect(inputs.every((i) => i.disabled)).toBe(true);
    // Locked to the correct names/values: enabled=true, disabled=false.
    expect(inputs.map((i) => i.value)).toEqual([
      "enabled",
      "true",
      "disabled",
      "false",
    ]);
    // No "add variation" affordance for boolean flags.
    expect(queryByText("flag.wizard.addVariation")).toBeNull();
    // Remove buttons render but are disabled.
    const removeButtons = Array.from(
      container.querySelectorAll("button"),
    ).filter((b) => b.getAttribute("aria-label") === "common.remove");
    expect(removeButtons).toHaveLength(2);
    expect(removeButtons.every((b) => b.disabled)).toBe(true);
  });

  it("keeps non-boolean variations editable and renders name/value validation errors", () => {
    const { container, getByText, getAllByText } = render(
      <VariationsEditor
        t={t}
        type="int"
        variations={[
          { id: 1, name: "", value: "1" }, // empty name -> errNameRequired
          { id: 2, name: "dup", value: "" }, // empty value -> errValueRequired + dup name
          { id: 3, name: "dup", value: "2" }, // duplicate name -> errNameDup
        ]}
        setVariations={() => {}}
      />,
    );
    expect(getByText("flag.wizard.errNameRequired")).toBeInTheDocument();
    expect(getAllByText("flag.wizard.errNameDup")).toHaveLength(2);
    expect(getByText("flag.wizard.errValueRequired")).toBeInTheDocument();
    // Unlike boolean, non-boolean names and values stay editable.
    expect(Array.from(container.querySelectorAll("input")).some((i) => i.disabled)).toBe(false);
  });
});

describe("VariationsEditor (json)", () => {
  const t = ((key: string) => key) as unknown as Tr;

  it("edits JSON values in a multi-line textarea and keeps names in inputs", () => {
    const value = JSON.stringify({ a: { b: [1, 2] } }, null, 2);
    const { container } = render(
      <VariationsEditor
        t={t}
        type="json"
        variations={[
          { id: 1, name: "control", value },
          { id: 2, name: "treatment", value: "{" },
        ]}
        setVariations={() => {}}
      />,
    );
    const areas = Array.from(container.querySelectorAll("textarea"));
    expect(areas.map((a) => a.value)).toEqual([value, "{"]);
    expect(Array.from(container.querySelectorAll("input")).map((i) => i.value)).toEqual([
      "control",
      "treatment",
    ]);
    expect(areas[1].className).toContain("border-destructive");
  });
});

describe("VariationsEditor (editing)", () => {
  const t = ((key: string) => key) as unknown as Tr;

  function Harness({ initial, onChange }: { initial: Variation[]; onChange: (vs: Variation[]) => void }) {
    const [variations, setVariations] = useState(initial);
    onChange(variations);
    return <VariationsEditor t={t} type="string" variations={variations} setVariations={setVariations} />;
  }

  const three = (): Variation[] => [
    { id: 1, name: "a", value: "x" },
    { id: 2, name: "b", value: "y" },
    { id: 3, name: "c", value: "z" },
  ];
  const removeButtons = () => screen.getAllByRole("button", { name: "common.remove" });

  const tests: { name: string; act: () => void; want: Pick<Variation, "name" | "value">[] }[] = [
    {
      name: "renames a variation",
      act: () => fireEvent.change(screen.getAllByPlaceholderText("flag.wizard.variationNamePlaceholder")[1], { target: { value: "beta" } }),
      want: [{ name: "a", value: "x" }, { name: "beta", value: "y" }, { name: "c", value: "z" }],
    },
    {
      name: "edits a variation value",
      act: () => fireEvent.change(screen.getAllByPlaceholderText("flag.wizard.value")[2], { target: { value: "w" } }),
      want: [{ name: "a", value: "x" }, { name: "b", value: "y" }, { name: "c", value: "w" }],
    },
    {
      name: "adds an empty treatment named after its position",
      act: () => fireEvent.click(screen.getByText("flag.wizard.addVariation")),
      want: [
        { name: "a", value: "x" },
        { name: "b", value: "y" },
        { name: "c", value: "z" },
        { name: "treatment-3", value: "" },
      ],
    },
    {
      name: "removes a variation, down to the two-variation floor",
      act: () => fireEvent.click(removeButtons()[0]),
      want: [{ name: "b", value: "y" }, { name: "c", value: "z" }],
    },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      let got: Variation[] = [];
      render(<Harness initial={three()} onChange={(vs) => (got = vs)} />);
      tt.act();
      expect(got.map(({ name, value }) => ({ name, value }))).toEqual(tt.want);
      // Removing stops at two variations.
      const removable = got.length > 2;
      expect(removeButtons().every((b) => (b as HTMLButtonElement).disabled === !removable)).toBe(true);
    });
  }
});
