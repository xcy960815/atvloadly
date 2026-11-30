import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import test from "node:test";

const localeDirectory = new URL("../../../locales/", import.meta.url);

function loadLocale(name) {
  return JSON.parse(
    readFileSync(new URL(`${name}.json`, localeDirectory), "utf8"),
  );
}

function localeNames() {
  return readdirSync(localeDirectory, { withFileTypes: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith(".json"))
    .map((entry) => entry.name.slice(0, -".json".length))
    .sort();
}

function flattenLocale(value, path = "", leaves = new Map()) {
  assert.equal(Array.isArray(value), false, `${path || "locale"} must not be an array`);

  if (typeof value === "string") {
    leaves.set(path, value);
    return leaves;
  }

  assert.equal(typeof value, "object", `${path || "locale"} must be an object or string`);
  assert.notEqual(value, null, `${path || "locale"} must not be null`);

  for (const [key, child] of Object.entries(value)) {
    flattenLocale(child, path ? `${path}.${key}` : key, leaves);
  }
  return leaves;
}

test("the interface ships only the Chinese catalog", () => {
  assert.deepEqual(localeNames(), ["zh_cn"]);

  const locale = flattenLocale(loadLocale("zh_cn"));
  assert.equal(locale.get("language"), "zh_cn");
  assert.equal(locale.get("home.table.button.refresh"), "刷新");
  assert.equal(locale.get("home.table.button.update"), "更新");
  assert.equal(locale.has("nav.language"), false);
});

test("the README is Chinese and its relative links resolve", () => {
  const file = "README.md";
  const document = readFileSync(new URL(`../../../${file}`, import.meta.url), "utf8");

  assert.match(document, /^atvloadly 是一个/m);
  assert.equal(document.includes("docs/readme/"), false);
  assert.ok(document.includes('srcset="./docs/preview/logo_dark.svg"'));
  assert.ok(document.includes('src="./docs/preview/logo.svg"'));

  for (const [, destination] of document.matchAll(/\[[^\]]+\]\((\.[^\s)]+)\)/g)) {
    assert.ok(
      existsSync(new URL(destination, new URL(`../../../${file}`, import.meta.url))),
      `${file} has a broken relative link to ${destination}`,
    );
  }
});
