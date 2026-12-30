import { BRAND_NAME, brandCopy } from "./brand.ts";
import assert from "node:assert/strict";
import test from "node:test";

test("brandCopy replaces the product name inherited from translations", () => {
  assert.equal(BRAND_NAME, "Gordon LLM Agent");
  assert.equal(
    brandCopy("Welcome back — enter your password to continue using ARTEX"),
    "Welcome back — enter your password to continue using Gordon LLM Agent",
  );
});

test("brandCopy preserves compatibility identifiers", () => {
  assert.equal(
    brandCopy("Start ARTEX with ARTEX_SANDBOX=required and ARTEX_BROWSER_HEADED=true"),
    "Start Gordon LLM Agent with ARTEX_SANDBOX=required and ARTEX_BROWSER_HEADED=true",
  );
});
