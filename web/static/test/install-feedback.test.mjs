import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

import { accountStatusLabel } from "../src/utils/install-feedback.mjs";

function loadLocale(name) {
  return JSON.parse(
    readFileSync(new URL(`../../../locales/${name}.json`, import.meta.url), "utf8"),
  );
}

function translate(locale) {
  return (key) => key.split(".").reduce((value, part) => value?.[part], locale);
}

test("localizes valid and invalid account statuses", () => {
  const zh = translate(loadLocale("zh_cn"));

  assert.equal(accountStatusLabel("valid", zh), "有效");
  assert.equal(accountStatusLabel("invalid", zh), "无效");
});

test("preserves unknown account statuses", () => {
  const zh = translate(loadLocale("zh_cn"));

  assert.equal(accountStatusLabel("  Pending  ", zh), "Pending");
  assert.equal(accountStatusLabel(undefined, zh), "—");
});
