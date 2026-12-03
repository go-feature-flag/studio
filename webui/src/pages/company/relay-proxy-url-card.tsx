import { useMemo } from "react";
import { useForm } from "@refinedev/react-hook-form";
import {
  useTranslate,
  type BaseRecord,
  type HttpError as RefineHttpError,
} from "@refinedev/core";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { HttpError } from "@/providers/http";
import { isHttpUrl } from "@/pages/flagsets/kind-form";

type RelayProxyUrlValues = { relayProxyUrl: string };

// The URL applications reach the relay proxy at, filled into the flag code
// samples in place of <your-relay-proxy-url>.
export function CompanyRelayProxyUrlCard({ companyId }: { companyId: string }) {
  const t = useTranslate();
  const schema = useMemo(
    () =>
      z.object({
        relayProxyUrl: z
          .string()
          .trim()
          .max(2048, t("common.maxChars"))
          // Same rule as the server: empty (clears it), or an http(s) URL.
          .refine((v) => v === "" || isHttpUrl(v), { message: t("company.relayProxyUrl.invalid") }),
      }),
    [t],
  );
  const form = useForm<BaseRecord, RefineHttpError, RelayProxyUrlValues>({
    resolver: zodResolver(schema),
    defaultValues: { relayProxyUrl: "" },
    refineCoreProps: {
      resource: "companies",
      action: "edit",
      id: companyId,
      redirect: false,
      successNotification: () => ({
        message: t("company.relayProxyUrl.saved"),
        type: "success",
      }),
      errorNotification: (error) => ({
        message:
          (error as HttpError | undefined)?.message ??
          t("companies.edit.error"),
        type: "error",
      }),
    },
  });

  const {
    refineCore: { onFinish, formLoading },
    handleSubmit,
    setError,
    control,
  } = form;

  const onSubmit = handleSubmit(async (values) => {
    try {
      await onFinish({ relayProxyUrl: values.relayProxyUrl });
    } catch (err) {
      const messages = err instanceof HttpError ? err.errors?.relayProxyUrl : undefined;
      if (messages) {
        setError("relayProxyUrl", { type: "server", message: messages.join(", ") });
      }
    }
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("company.relayProxyUrl.title")}</CardTitle>
        <CardDescription className="mt-1.5">
          {t("company.relayProxyUrl.description")}
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Form {...form}>
          <form onSubmit={onSubmit} className="flex max-w-xl flex-col gap-4">
            <FormField
              control={control}
              name="relayProxyUrl"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t("company.relayProxyUrl.label")}</FormLabel>
                  <FormControl>
                    <Input
                      inputMode="url"
                      placeholder={t("company.relayProxyUrl.placeholder")}
                      {...field}
                      value={field.value ?? ""}
                    />
                  </FormControl>
                  <FormDescription>{t("company.relayProxyUrl.hint")}</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
            <div>
              <Button type="submit" disabled={formLoading}>
                {formLoading ? t("common.saving") : t("common.save")}
              </Button>
            </div>
          </form>
        </Form>
      </CardContent>
    </Card>
  );
}

CompanyRelayProxyUrlCard.displayName = "CompanyRelayProxyUrlCard";
