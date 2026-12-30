export const BRAND_NAME = "Gordon LLM Agent";

// User-facing copy inherited from ARTEX keeps its wording and translations.
// Replace only the standalone product name so technical identifiers such as
// ARTEX_RUNNER_TOKEN and ARTEX_SANDBOX remain valid.
export function brandCopy(text: string): string {
  return text.replace(/\bARTEX\b/g, BRAND_NAME);
}
