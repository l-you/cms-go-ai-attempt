import { expect, it } from "vitest";
import { parsePreviewGrant } from "./media-preview-grant.ts";

const now = Date.parse("2026-11-19T12:00:00Z");
const expiresAt = "2026-11-19T12:01:00Z";
const url = "https://objects.example.test/blob?X-Amz-Signature=fixture";

it("retains a fresh image capability and recognizes missing media", () => {
  expect(parsePreviewGrant({ url, expiresAt }, now)).toEqual({
    url,
    expiresAt: Date.parse(expiresAt),
  });
  expect(parsePreviewGrant(null, now)).toBeNull();
});

it("refuses a capability whose deadline has already passed", () => {
  expect(() => parsePreviewGrant({ url, expiresAt: "2026-11-19T12:00:00Z" }, now)).toThrow();
  expect(() => parsePreviewGrant({ url, expiresAt: "invalid" }, now)).toThrow();
});

it("refuses credentials, fragments and unsafe image URL schemes", () => {
  for (const target of [
    "https://user:secret@objects.example.test/blob",
    "https://objects.example.test/blob#token",
    "data:image/png;base64,AA",
    "javascript:alert(1)",
    "http://objects.example.test/blob",
  ]) {
    expect(() => parsePreviewGrant({ url: target, expiresAt }, now)).toThrow();
  }
});

it("permits the numeric loopback image origin used by native acceptance", () => {
  const local = "http://127.0.0.1:9000/blob?X-Amz-Signature=fixture";
  expect(parsePreviewGrant({ url: local, expiresAt }, now)?.url).toBe(local);
});
