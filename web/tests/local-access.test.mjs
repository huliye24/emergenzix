import assert from "node:assert/strict";
import test from "node:test";

const { isLocalDevelopmentRequest, safeLocalReturnTo } = await import(
  "../src/lib/localAccess.ts"
);

test("local development bypass is limited to loopback hosts", () => {
  assert.equal(isLocalDevelopmentRequest("development", "localhost"), true);
  assert.equal(isLocalDevelopmentRequest("development", "127.0.0.1"), true);
  assert.equal(isLocalDevelopmentRequest("development", "::1"), true);
  assert.equal(isLocalDevelopmentRequest("production", "localhost"), false);
  assert.equal(isLocalDevelopmentRequest("development", "192.168.1.20"), false);
});

test("local access redirects only to safe same-origin paths", () => {
  assert.equal(safeLocalReturnTo("/evolution?tab=population"), "/evolution?tab=population");
  assert.equal(safeLocalReturnTo("//example.com"), "/evolution");
  assert.equal(safeLocalReturnTo("https://example.com"), "/evolution");
  assert.equal(safeLocalReturnTo(null), "/evolution");
});
