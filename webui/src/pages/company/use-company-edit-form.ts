import { useForm, type UseFormProps } from "@refinedev/react-hook-form";
import {
  useTranslate,
  type BaseRecord,
  type HttpError as RefineHttpError,
} from "@refinedev/core";
import type { FieldValues } from "react-hook-form";
import { HttpError } from "@/providers/http";

type Options<T extends FieldValues> = Pick<
  UseFormProps<BaseRecord, RefineHttpError, T>,
  "resolver" | "defaultValues"
> & { successMessage: string };

// Each card on the company page edits its own fields of the same company and
// saves them on its own, with its own success message.
export function useCompanyEditForm<T extends FieldValues>(
  companyId: string,
  { successMessage, ...formProps }: Options<T>,
) {
  const t = useTranslate();
  return useForm<BaseRecord, RefineHttpError, T>({
    ...formProps,
    refineCoreProps: {
      resource: "companies",
      action: "edit",
      id: companyId,
      redirect: false,
      successNotification: () => ({ message: successMessage, type: "success" }),
      errorNotification: (error) => ({
        message:
          (error as HttpError | undefined)?.message ??
          t("companies.edit.error"),
        type: "error",
      }),
    },
  });
}
