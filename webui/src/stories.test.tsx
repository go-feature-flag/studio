import { useList, useOne } from "@refinedev/core";
import {
  composeStories,
  composeStory,
  setProjectAnnotations,
} from "@storybook/react-vite";
import { act, cleanup, render, screen } from "@testing-library/react";
import {
  type ComponentType,
  lazy,
  Suspense,
  useEffect,
  useState,
} from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import preview from "../.storybook/preview";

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

const realSetTimeout = globalThis.setTimeout;

const STEP_MS = 50;
// Longer than any delay before a story reaches its loaded state (the longest,
// the flag search debounce, is 300ms).
const QUIET_MS = 1000;
const LIMIT_MS = 10_000;

type Fiber = {
  tag: number;
  memoizedState: unknown;
  child: Fiber | null;
  sibling: Fiber | null;
  stateNode: { current: Fiber };
};

// A Suspense boundary showing its fallback (a lazy import or another
// suspension still pending). Read from React's fiber tree, reached through the
// key React sets on the render container: Suspense fibers are tag 13, with a
// non-null memoizedState while the fallback is shown.
function suspended(): boolean {
  const pending = (fiber: Fiber | null): boolean =>
    !!fiber &&
    ((fiber.tag === 13 && fiber.memoizedState !== null) ||
      pending(fiber.child) ||
      pending(fiber.sibling));
  return [...document.body.children].some((container) => {
    const key = Object.keys(container).find((k) =>
      k.startsWith("__reactContainer$"),
    );
    const root = key && (container as never as Record<string, Fiber>)[key];
    return !!root && pending(root.stateNode.current);
  });
}

// Plays the story's timers on a fake clock, in order and without real waiting,
// until its DOM hasn't changed for QUIET_MS and nothing is suspended: delayed
// or chained requests, debounces and React Query's setTimeout(0) renders all
// land before the check. Each step ends an act(), so effects started by a
// render schedule their timers before the next step. A lazy import resolves
// on real module loading instead, so a suspended step also waits 10ms of real
// time: up to 2s in all before failing.
// ponytail: a story is still checked while loading if a timer over QUIET_MS
// precedes its loaded state, or if it waits on a real-time promise outside
// Suspense (fetch, a delayed module). No story does today; if one must, give
// it a play function or a `ready` assertion that waits for its loaded content.
async function waitForStory(story: string) {
  let last = document.body.innerHTML;
  let quiet = 0;
  for (let elapsed = 0; elapsed < LIMIT_MS; elapsed += STEP_MS) {
    await act(() => vi.advanceTimersByTimeAsync(STEP_MS));
    if (suspended()) {
      await act(() => new Promise((resolve) => realSetTimeout(resolve, 10)));
    }
    const html = document.body.innerHTML;
    quiet = html === last && !suspended() ? quiet + STEP_MS : 0;
    if (quiet >= QUIET_MS) return;
    last = html;
  }
  throw new Error(
    suspended()
      ? `${story}: still suspended after ${LIMIT_MS}ms`
      : `${story}: DOM still changing after ${LIMIT_MS}ms`,
  );
}

const loaded = (ready: boolean) => <p>{ready ? "loaded" : "loading"}</p>;

function useAfter(ms: number, start = true) {
  const [done, setDone] = useState(false);
  useEffect(() => {
    if (!start) return;
    const id = setTimeout(() => setDone(true), ms);
    return () => clearTimeout(id);
  }, [ms, start]);
  return done;
}

// A request that starts only after a timer.
function DelayedRequest() {
  const enabled = useAfter(30);
  const { result } = useList({ resource: "teams", queryOptions: { enabled } });
  return loaded(result.data.length > 0);
}

// A request that starts on a timer set once a first request has loaded.
function ChainedRequest() {
  const first = useOne({ resource: "teams", id: "t-core" });
  const enabled = useAfter(15, !!first.result);
  const second = useOne({
    resource: "flagsets",
    id: "fs-web",
    queryOptions: { enabled },
  });
  return loaded(!!second.result);
}

// A render a debounce later, as long as the app's longest one.
function Debounced() {
  return loaded(useAfter(300));
}

// A lazy import whose chunk takes real time to load.
const LazyLoaded = lazy(() =>
  new Promise((resolve) => realSetTimeout(resolve, 30)).then(() => ({
    default: () => loaded(true),
  })),
);
function LazyImport() {
  return (
    <Suspense fallback={loaded(false)}>
      <LazyLoaded />
    </Suspense>
  );
}

const NeverLoaded = lazy(() => new Promise<never>(() => {}));
function NeverResolves() {
  return (
    <Suspense fallback={loaded(false)}>
      <NeverLoaded />
    </Suspense>
  );
}

function NeverSettles() {
  const [n, setN] = useState(0);
  useEffect(() => {
    const id = setTimeout(() => setN(n + 1), STEP_MS);
    return () => clearTimeout(id);
  }, [n]);
  return <p>{n}</p>;
}

// Leaves an animation frame pending after unmount, as recharts' Animate can.
function Animating() {
  useEffect(() => {
    const frame = () => requestAnimationFrame(frame);
    frame();
  }, []);
  return <p>animating</p>;
}

function NextFrame() {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    const id = requestAnimationFrame(() => setReady(true));
    return () => cancelAnimationFrame(id);
  }, []);
  return loaded(ready);
}

const probe = (component: ComponentType) =>
  composeStory({}, { title: "Probe", component }) as ComponentType;

describe("stories", () => {
  let consoleError: ReturnType<typeof vi.spyOn>;
  beforeEach(() => {
    // Date stays real so fixtures' relative dates render as usual. Animation
    // frames and performance.now() share the fake clock: jsdom backs real
    // frames with a setInterval that restoring real timers would drop while
    // a frame is still pending, stalling frames in every later story.
    vi.useFakeTimers({
      toFake: [
        "setTimeout",
        "clearTimeout",
        "setInterval",
        "clearInterval",
        "requestAnimationFrame",
        "cancelAnimationFrame",
        "performance",
      ],
    });
    consoleError = vi.spyOn(console, "error");
  });
  afterEach(() => {
    consoleError.mockRestore();
    // Unmount while the clock is still fake, so cleanup timers are dropped with it.
    cleanup();
    vi.useRealTimers();
  });

  it("finds stories", () => {
    expect(cases.length).toBeGreaterThan(0);
  });

  it.each([
    ["DelayedRequest", DelayedRequest],
    ["ChainedRequest", ChainedRequest],
    ["Debounced", Debounced],
    ["LazyImport", LazyImport],
  ])("waits for a %s story to load", async (name, component) => {
    const Story = probe(component);
    render(<Story />);
    await waitForStory(name);
    expect(screen.getByText("loaded")).toBeInTheDocument();
  });

  it.each([
    ["NeverSettles", NeverSettles, "DOM still changing"],
    ["NeverResolves", NeverResolves, "still suspended"],
  ])(
    "fails, naming the %s story, when it never loads",
    async (name, component, reason) => {
      const Story = probe(component);
      render(<Story />);
      await expect(waitForStory(name)).rejects.toThrow(
        `${name}: ${reason} after ${LIMIT_MS}ms`,
      );
    },
  );

  // Two tests in a row: an animation left running by one story must not stop
  // animation frames in the next.
  it("leaves an animation running", async () => {
    const Story = probe(Animating);
    render(<Story />);
    await waitForStory("Animating");
  });
  it("still runs animation frames in the next story", async () => {
    const Story = probe(NextFrame);
    render(<Story />);
    await waitForStory("NextFrame");
    expect(screen.getByText("loaded")).toBeInTheDocument();
  });

  it.each(cases)(
    "%s renders",
    async (name, Story) => {
      render(<Story />);
      await waitForStory(name);
      // React reports bad keys, invalid DOM nesting, etc. via console.error.
      expect(consoleError).not.toHaveBeenCalled();
    },
    // Above the wait's real-time worst case (2s suspended, plus rendering
    // every fake step), with room for CI's --coverage slowdown.
    15_000,
  );
});
