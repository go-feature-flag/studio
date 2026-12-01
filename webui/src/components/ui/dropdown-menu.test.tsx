/* eslint-disable jsx-a11y/tabindex-no-positive -- the page layouts under test need positive tabindex to check the menu follows the browser order. */
import type { ReactNode } from "react";
import { describe, it, expect } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "./dropdown-menu";

const defaultBefore = <button>Before</button>;
const defaultAfter = <button>After</button>;

function renderMenu({
  before = defaultBefore,
  after = defaultAfter,
  triggerTabIndex,
}: { before?: ReactNode; after?: ReactNode; triggerTabIndex?: number }) {
  return render(
    <>
      {before}
      <DropdownMenu>
        <DropdownMenuTrigger tabIndex={triggerTabIndex}>Account</DropdownMenuTrigger>
        <DropdownMenuContent>
          <DropdownMenuItem>Profile</DropdownMenuItem>
          <DropdownMenuItem>Logout</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      {after}
    </>,
  );
}

const tab = "{Tab}";
const shiftTab = "{Shift>}{Tab}{/Shift}";

describe("DropdownMenu keyboard", () => {
  const tests: {
    name: string;
    key: string;
    want: string;
    before?: ReactNode;
    after?: ReactNode;
    triggerTabIndex?: number;
  }[] = [
    { name: "Tab closes the menu and moves past the trigger", key: tab, want: "After" },
    { name: "Shift+Tab closes the menu and moves before the trigger", key: shiftTab, want: "Before" },
    { name: "Escape still closes the menu and returns to the trigger", key: "{Escape}", want: "Account" },
    {
      name: "Tab from a positive tabindex trigger goes to the next positive tabindex",
      key: tab,
      triggerTabIndex: 1,
      after: (
        <>
          <button>After</button>
          <button tabIndex={3}>Three</button>
          <button tabIndex={2}>Two</button>
        </>
      ),
      want: "Two",
    },
    {
      name: "Tab from the last positive tabindex goes to the first tabindex 0 element",
      key: tab,
      triggerTabIndex: 1,
      want: "Before",
    },
    {
      name: "Shift+Tab from the first tabindex 0 element goes to the highest positive tabindex",
      key: shiftTab,
      before: (
        <>
          <button tabIndex={2}>Two</button>
          <button tabIndex={1}>One</button>
        </>
      ),
      want: "Two",
    },
    {
      name: "Tab stops on a details summary",
      key: tab,
      after: (
        <>
          <details>
            <summary>More</summary>
          </details>
          <button>After</button>
        </>
      ),
      want: "More",
    },
    {
      name: "Tab stops on a contenteditable editor",
      key: tab,
      after: (
        <>
          <div contentEditable suppressContentEditableWarning>
            Editor
          </div>
          <button>After</button>
        </>
      ),
      want: "Editor",
    },
    {
      name: "Tab skips inert, disabled and tabindex -1 elements",
      key: tab,
      after: (
        <>
          <div inert>
            <button>Inert</button>
          </div>
          <button disabled>Disabled</button>
          <button tabIndex={-1}>Skipped</button>
          <button>After</button>
        </>
      ),
      want: "After",
    },
    { name: "Tab with nothing after the trigger stays on it", key: tab, after: null, want: "Account" },
    { name: "Shift+Tab with nothing before the trigger stays on it", key: shiftTab, before: null, want: "Account" },
  ];
  it.each(tests)("$name", async ({ key, want, ...layout }) => {
    const user = userEvent.setup();
    renderMenu(layout);
    screen.getByRole("button", { name: "Account" }).focus();
    await user.keyboard("{Enter}");
    await waitFor(() => expect(screen.getByRole("menuitem", { name: "Profile" })).toHaveFocus());

    await user.keyboard(key);

    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());
    await waitFor(() => expect(screen.getByText(want)).toHaveFocus());
  });
});
