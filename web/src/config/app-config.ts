import { t } from "@/i18n";

import packageJson from "../../package.json";
import { BRAND_NAME, brandCopy } from "./brand";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: BRAND_NAME,
  version: packageJson.version,
  copyright: `© ${currentYear}, ${BRAND_NAME}.`,
  meta: {
    title: brandCopy(t("ARTEX — Autonomous Penetration Testing Console")),
    description: t("Console for the LLM-driven autonomous penetration testing system"),
  },
};
