import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useForm as useRHForm } from "react-hook-form";
import { HttpError } from "@/providers/http";

// Same harness as details.test.tsx: plain react-hook-form plus a stubbed refineCore.
const h = vi.hoisted(() => ({
  onFinish: vi.fn(),
  refineCoreProps: undefined as unknown as {
    id: string;
    successNotification: () => { message: string };
    errorNotification: (e?: unknown) => { message: string };
  },
}));

vi.mock("@refinedev/core", () => ({ useTranslate: () => (key: string) => key }));
vi.mock("@refinedev/react-hook-form", () => ({
  useForm: ({ refineCoreProps, ...opts }: { refineCoreProps: typeof h.refineCoreProps }) => {
    h.refineCoreProps = refineCoreProps;
    return { ...useRHForm(opts), refineCore: { onFinish: h.onFinish, formLoading: false } };
  },
}));

import { CompanyRelayProxyUrlCard } from "./relay-proxy-url-card";

beforeEach(() => {
  h.onFinish.mockReset();
  h.onFinish.mockResolvedValue({});
});

const urlInput = () => screen.getByRole("textbox", { name: "company.relayProxyUrl.label" });

async function submit(value: string) {
  const user = userEvent.setup();
  render(<CompanyRelayProxyUrlCard companyId="c1" />);
  if (value) await user.type(urlInput(), value);
  await user.click(screen.getByRole("button", { name: "common.save" }));
}

describe("CompanyRelayProxyUrlCard", () => {
  it("edits the given company via refine, with success and error notifications", () => {
    render(<CompanyRelayProxyUrlCard companyId="c1" />);
    expect(h.refineCoreProps).toMatchObject({ resource: "companies", action: "edit", id: "c1", redirect: false });
    expect(h.refineCoreProps.successNotification().message).toBe("company.relayProxyUrl.saved");
    expect(h.refineCoreProps.errorNotification(new HttpError("down", 503)).message).toBe("down");
    expect(h.refineCoreProps.errorNotification(undefined).message).toBe("companies.edit.error");
  });

  const saves = [
    { name: "saves a trimmed https URL", value: "  https://relay.acme.com  ", want: "https://relay.acme.com" },
    { name: "saves an http URL", value: "http://relay:1031", want: "http://relay:1031" },
    { name: "saves empty to clear the URL", value: "", want: "" },
  ];
  for (const tt of saves) {
    it(tt.name, async () => {
      await submit(tt.value);
      await waitFor(() => expect(h.onFinish).toHaveBeenCalledWith({ relayProxyUrl: tt.want }));
    });
  }

  // The last two would break the double-quoted strings of the code samples.
  for (const value of ["relay.acme.com", "ftp://relay.acme.com", 'https://relay.acme.com/?q="blue"', "https://relay.acme.com/$x"]) {
    it(`rejects ${value}`, async () => {
      await submit(value);
      expect(await screen.findByText("company.relayProxyUrl.invalid")).toBeInTheDocument();
      expect(h.onFinish).not.toHaveBeenCalled();
    });
  }

  it("maps the server's relayProxyUrl error onto the field", async () => {
    h.onFinish.mockRejectedValue(new HttpError("validation failed", 400, { relayProxyUrl: ["too long"] }));
    await submit("https://relay.acme.com");
    expect(await screen.findByText("too long")).toBeInTheDocument();
  });

  it("an HttpError without field errors leaves the field valid", async () => {
    h.onFinish.mockRejectedValue(new HttpError("down", 503));
    await submit("https://relay.acme.com");
    await waitFor(() => expect(h.onFinish).toHaveBeenCalled());
    expect(urlInput()).toHaveAttribute("aria-invalid", "false");
  });
});
