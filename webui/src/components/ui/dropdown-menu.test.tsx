/* eslint-disable jsx-a11y/tabindex-no-positive -- the page layouts under test need positive tabindex to check the menu follows the browser order. */
import type { ReactNode } from "react";
import { describe, it, expect } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Dialog, DialogContent, DialogTitle } from "./dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "./dropdown-menu";

const defaultBefore = <button>Before</button>;
const defaultAfter = <button>After</button>;

// Like the mobile sidebar: a modal Sheet (Radix Dialog) whose close button is hidden.
function inDialog(page: ReactNode) {
  return (
    <Dialog open>
      <DialogContent showCloseButton={false} aria-describedby={undefined}>
        <DialogTitle>Sidebar</DialogTitle>
        {page}
      </DialogContent>
    </Dialog>
  );
}

function renderMenu({
  before = defaultBefore,
  after = defaultAfter,
  triggerTabIndex,
  wrap = (page) => page,
  outside,
}: {
  before?: ReactNode;
  after?: ReactNode;
  triggerTabIndex?: number;
  wrap?: (page: ReactNode) => ReactNode;
  outside?: ReactNode;
}) {
  return render(
    <>
      {outside}
      {wrap(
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
      )}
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
    wrap?: (page: ReactNode) => ReactNode;
    outside?: ReactNode;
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
    {
      name: "Tab skips controls in a disabled fieldset but not its first legend",
      key: tab,
      after: (
        <>
          <fieldset disabled>
            <legend>
              <button>Legend</button>
            </legend>
            <button>Inside</button>
          </fieldset>
          <button>After</button>
        </>
      ),
      want: "Legend",
    },
    {
      name: "Tab skips a disabled fieldset without a legend",
      key: tab,
      after: (
        <>
          <fieldset disabled>
            <button>Inside</button>
          </fieldset>
          <button>After</button>
        </>
      ),
      want: "After",
    },
    {
      name: "Tab skips an element whose tabindex is invalid",
      key: tab,
      after: (
        <>
          <div dangerouslySetInnerHTML={{ __html: '<span tabindex="x">Invalid</span><span tabindex="">Empty</span>' }} />
          <button>After</button>
        </>
      ),
      want: "After",
    },
    {
      name: "Tab skips contenteditable false and inherit",
      key: tab,
      after: (
        <>
          <div contentEditable={false} suppressContentEditableWarning>
            Readonly
          </div>
          <div dangerouslySetInnerHTML={{ __html: '<span contenteditable="inherit">Inherit</span>' }} />
          <button>After</button>
        </>
      ),
      want: "After",
    },
    {
      name: "Shift+Tab lands on the editing host, not an editor nested in it",
      key: shiftTab,
      before: (
        <div contentEditable suppressContentEditableWarning aria-label="Editor">
          <span contentEditable suppressContentEditableWarning>
            Nested
          </span>
        </div>
      ),
      want: "Editor",
    },
    {
      name: "Shift+Tab stops on a nested editor that has its own tabindex",
      key: shiftTab,
      before: (
        <div contentEditable suppressContentEditableWarning aria-label="Editor">
          <div contentEditable suppressContentEditableWarning role="textbox" tabIndex={0} aria-label="Own stop">
            Own
          </div>
        </div>
      ),
      want: "Own stop",
    },
    {
      name: "Shift+Tab stops on an editor nested under a non-editable island",
      key: shiftTab,
      before: (
        <div contentEditable suppressContentEditableWarning aria-label="Editor">
          <div contentEditable={false} suppressContentEditableWarning>
            <div contentEditable suppressContentEditableWarning role="textbox" aria-label="Island">
              Island
            </div>
          </div>
        </div>
      ),
      want: "Island",
    },
    {
      name: "Tab stops on an unchecked radio when the checked one is disabled",
      key: tab,
      after: (
        <>
          <input type="radio" name="side" aria-label="Free" />
          <input type="radio" name="side" aria-label="Locked" defaultChecked disabled />
        </>
      ),
      want: "Free",
    },
    {
      name: "Tab stops on an unchecked radio when the checked one has tabindex -1",
      key: tab,
      after: (
        <>
          <input type="radio" name="side" aria-label="Free" />
          <input type="radio" name="side" aria-label="Skipped" defaultChecked tabIndex={-1} />
        </>
      ),
      want: "Free",
    },
    {
      name: "Tab stops on an unchecked radio when the checked one is inert",
      key: tab,
      after: (
        <>
          <input type="radio" name="side" aria-label="Free" />
          <div inert>
            <input type="radio" name="side" aria-label="Inert" defaultChecked />
          </div>
        </>
      ),
      want: "Free",
    },
    {
      name: "Tab stops on each radio of an unchecked group met from outside it",
      key: tab,
      before: <input type="radio" name="side" aria-label="A" />,
      after: (
        <>
          <input type="radio" name="side" aria-label="B" />
          <button>Next</button>
          <input type="radio" name="side" aria-label="C" />
        </>
      ),
      want: "B",
    },
    {
      name: "Tab stops on an unchecked radio whose same-name group is in another form",
      key: tab,
      after: (
        <>
          <form id="form-a" />
          <form id="form-b" />
          <input type="radio" name="side" form="form-b" aria-label="Other form" />
          <input type="radio" name="side" form="form-a" aria-label="Checked" defaultChecked />
        </>
      ),
      want: "Other form",
    },
    {
      name: "Tab in a dialog skips a radio whose group is checked outside the dialog",
      key: tab,
      outside: <input type="radio" name="side" aria-label="Outside" defaultChecked />,
      wrap: inDialog,
      before: <a href="/">Logo</a>,
      after: <input type="radio" name="side" aria-label="Inside" />,
      want: "Logo",
    },
    {
      name: "Tab goes to the checked radio of a group",
      key: tab,
      after: (
        <>
          <input type="radio" name="side" aria-label="Left" />
          <input type="radio" name="side" aria-label="Right" defaultChecked />
        </>
      ),
      want: "Right",
    },
    {
      name: "Tab enters an unchecked radio group on its first radio",
      key: tab,
      after: (
        <>
          <input type="radio" name="side" aria-label="Left" />
          <input type="radio" name="side" aria-label="Right" />
        </>
      ),
      want: "Left",
    },
    {
      name: "Shift+Tab enters an unchecked radio group on its last radio",
      key: shiftTab,
      before: (
        <>
          <input type="radio" name="side" aria-label="Left" />
          <input type="radio" name="side" aria-label="Right" />
        </>
      ),
      want: "Right",
    },
    {
      name: "Tab from the last element of a modal dialog wraps to its first",
      key: tab,
      wrap: inDialog,
      before: <a href="/">Logo</a>,
      after: null,
      want: "Logo",
    },
    {
      name: "Shift+Tab from the first element of a modal dialog wraps to its last",
      key: shiftTab,
      wrap: inDialog,
      before: null,
      after: <a href="/">Last</a>,
      want: "Last",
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
    const wanted = screen.queryByLabelText(want) ?? screen.getByText(want);
    await waitFor(() => expect(wanted).toHaveFocus());
  });
});
