// The relay proxy's notifier kinds: logo, form fields and target of each, in
// the order of the kind cards. The notifiers tab and dialog are built from this
// table; labels and hints are in i18n (flagset.settings.notifiers). Adding a
// kind: add it to NotifierKind (types/api.ts), here, to en.json, and to the
// server's validateNotifiers.

import { WebhookIcon } from "lucide-react";
import discordLogo from "@/assets/notifiers/discord.svg";
import teamsLogo from "@/assets/notifiers/microsoftteams.svg";
import slackLogo from "@/assets/notifiers/slack.svg";
import type { KindDef } from "@/pages/flagsets/kind-form";
import type { Notifier, NotifierKind } from "@/types/api";

// The chat kinds only take the URL of an incoming webhook.
const chat = (logo: string): KindDef<Notifier> => ({
  logo,
  fields: [{ key: "webhookUrl", type: "url", required: true }],
  target: (n) => n.webhookUrl,
});

export const NOTIFIER_KINDS: Record<NotifierKind, KindDef<Notifier>> = {
  slack: chat(slackLogo),
  discord: chat(discordLogo),
  microsoftteams: chat(teamsLogo),
  webhook: {
    logo: WebhookIcon,
    fields: [
      { key: "endpointUrl", type: "url", required: true },
      { key: "secret", type: "secret" },
      { key: "headers", type: "pairs" },
    ],
    target: (n) => n.endpointUrl,
  },
};
