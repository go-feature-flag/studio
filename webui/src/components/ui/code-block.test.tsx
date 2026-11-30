import { describe, it, expect, vi, beforeEach } from "vitest";
import { render } from "@testing-library/react";

// Drive the theme the hook reads.
const themeState = vi.hoisted(() => ({ theme: "light" as string }));
vi.mock("@/components/refine-ui/theme/theme-provider", () => ({
  useTheme: () => ({ theme: themeState.theme }),
}));

import { CodeBlock, REGISTERED_LANGUAGES } from "./code-block";

beforeEach(() => {
  themeState.theme = "light";
});

describe("CodeBlock", () => {
  it("registers the expected set of languages", () => {
    expect(REGISTERED_LANGUAGES).toContain("go");
    expect(REGISTERED_LANGUAGES).toContain("typescript");
    expect(REGISTERED_LANGUAGES).toContain("yaml");
    expect(REGISTERED_LANGUAGES).toContain("json");
    expect(REGISTERED_LANGUAGES.length).toBe(12);
  });

  it.each([
    { theme: "light", code: "const x = 1;", language: "typescript" },
    { theme: "dark", code: "let y = 2", language: "go" },
  ] as const)("renders the code under an explicit $theme theme", ({ theme, code, language }) => {
    themeState.theme = theme;
    const { container } = render(<CodeBlock code={code} language={language} />);
    expect(container.textContent).toContain(code);
  });

  it("renders under the system theme and removes the matchMedia change listener on unmount", () => {
    themeState.theme = "system";
    const remove = vi.fn();
    const mql = {
      matches: false,
      addEventListener: vi.fn(),
      removeEventListener: remove,
    };
    const spy = vi
      .spyOn(window, "matchMedia")
      .mockReturnValue(mql as unknown as MediaQueryList);

    const { container, unmount } = render(<CodeBlock code="z := 3" language="go" />);
    expect(container.textContent).toContain("z := 3");
    unmount();

    expect(remove).toHaveBeenCalled();
    spy.mockRestore();
  });
});
