// For more info, see https://github.com/storybookjs/eslint-plugin-storybook#configuration-flat-config-format
import storybook from "eslint-plugin-storybook";

import js from "@eslint/js";
import jsxA11y from "eslint-plugin-jsx-a11y";
import reactHooks from "eslint-plugin-react-hooks";
import reactRefresh from "eslint-plugin-react-refresh";
import globals from "globals";
import tseslint from "typescript-eslint";

// Props whose string value is shown to the user (or read by a screen reader).
const I18N_PROPS =
  "/^(aria-label|placeholder|title|alt|label|description|hint|tooltip|text|message|subtitle|heading)$/";

export default tseslint.config(
  // Build output, plus vendored third-party components (copied from
  // react-querybuilder-shadcn-ui).
  {
    ignores: [
      "dist",
      "storybook-static",
      "coverage",
      "src/components/react-querybuilder-shadcn-ui/**",
    ],
  },
  {
    extends: [
      js.configs.recommended,
      ...tseslint.configs.recommended,
      jsxA11y.flatConfigs.recommended,
    ],
    files: ["**/*.{ts,tsx}"],
    languageOptions: {
      ecmaVersion: 2020,
      globals: globals.browser,
    },
    plugins: {
      "react-hooks": reactHooks,
      "react-refresh": reactRefresh,
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      "react-refresh/only-export-components": [
        "warn",
        { allowConstantExport: true },
      ],
    },
  },
  // User-facing text goes through i18n (t("key") with the key in en.json).
  // Flags inline English in JSX children and in text-bearing props; stories
  // and tests are exempt because their fixtures are not shipped UI.
  {
    files: ["src/**/*.tsx"],
    ignores: ["**/*.stories.tsx", "**/*.test.tsx"],
    rules: {
      "no-restricted-syntax": [
        "error",
        ...[
          "JSXText[value=/[A-Za-z]/]",
          "JSXElement > JSXExpressionContainer > Literal[value=/[A-Za-z]/]",
          `JSXAttribute[name.name=${I18N_PROPS}] > Literal[value=/[A-Za-z]/]`,
          `JSXAttribute[name.name=${I18N_PROPS}] > JSXExpressionContainer > TemplateLiteral > TemplateElement[value.raw=/[A-Za-z]/]`,
        ].map((selector) => ({
          selector,
          message:
            'Untranslated text: use t("key") with the key in src/i18n/locales/en.json.',
        })),
      ],
    },
  },
  storybook.configs["flat/recommended"]
);
