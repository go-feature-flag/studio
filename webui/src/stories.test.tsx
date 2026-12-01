import { composeStories, setProjectAnnotations } from "@storybook/react-vite";
import { act, render } from "@testing-library/react";
import type { ComponentType } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import preview, { unansweredRequests } from "../.storybook/preview";

// Smoke-render every story with the real preview decorators (theme, Refine,
// i18n), so a story broken by a component change fails CI instead of rotting.
// Annotations are applied here rather than in setup.ts so the preview's real
// @refinedev/core import never leaks into tests that mock it.
setProjectAnnotations(preview);

type StoryModule = Parameters<typeof composeStories>[0];

const modules = import.meta.glob<StoryModule>("./**/*.stories.tsx", {
  eager: true,
});

const cases = Object.entries(modules).flatMap(([file, mod]) =>
  Object.entries(composeStories(mod)).map(
    ([name, Story]) => [`${file} › ${name}`, Story as ComponentType] as const,
  ),
);

const TIMEOUT_MS = 3000;

// Story data comes only from the preview's data provider. Done once it had
// answered every request (LOADING ones never are) before a tick and the DOM
// didn't change during it: React Query renders an answer a setTimeout(0)
// later, inside that tick, and a request the render starts (a chained one)
// is unanswered at the next check.
async function waitForData(story: string) {
  const deadline = Date.now() + TIMEOUT_MS;
  let last = "";
  while (Date.now() < deadline) {
    const answered = unansweredRequests() === 0;
    await act(() => new Promise((resolve) => setTimeout(resolve, 5)));
    const html = document.body.innerHTML;
    if (answered && html === last) return;
    last = html;
  }
  throw new Error(
    `${story}: ${unansweredRequests()} data request(s) still unanswered after ${TIMEOUT_MS}ms`,
  );
}

describe("stories", () => {
  let consoleError: ReturnType<typeof vi.spyOn>;
  beforeEach(() => {
    consoleError = vi.spyOn(console, "error");
  });
  afterEach(() => {
    consoleError.mockRestore();
  });

  it("finds stories", () => {
    expect(cases.length).toBeGreaterThan(0);
  });

  it.each(cases)("%s renders", async (name, Story) => {
    render(<Story />);
    await waitForData(name);
    // React reports bad keys, invalid DOM nesting, etc. via console.error.
    expect(consoleError).not.toHaveBeenCalled();
  });
});
