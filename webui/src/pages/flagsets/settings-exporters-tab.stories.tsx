import type { Meta, StoryObj } from "@storybook/react-vite";
import { userEvent, within } from "storybook/test";

import { LOADING } from "../../../.storybook/fixtures";
import { ExportersTab } from "./settings-exporters-tab";

const meta = {
  title: "Pages/Flagsets/ExportersTab",
  component: ExportersTab,
  tags: ["autodocs"],
  args: { flagsetId: "fs-web", canManage: true },
} satisfies Meta<typeof ExportersTab>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Admin: Story = {};
// Editors see the exporters read-only, with a warning.
export const ReadOnly: Story = { args: { canManage: false } };
export const Empty: Story = { parameters: { data: { "/exporters": [] } } };
export const Loading: Story = { parameters: { data: { "/exporters": LOADING } } };
export const AddDialog: Story = {
  play: async ({ canvasElement }) => {
    await userEvent.click(
      await within(canvasElement).findByRole("button", { name: /add amazon s3 exporter for tracking events/i }),
    );
  },
};
