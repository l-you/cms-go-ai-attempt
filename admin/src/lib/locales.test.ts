import { describe, expect, it } from "vitest";
import { isLocale, locales } from "./locales.ts";

describe("locale registry", () => {
  it("accepts exactly the eight approved locale codes", () => {
    expect(locales).toEqual([
      "en-US",
      "uk-UA",
      "de-DE",
      "hi-IN",
      "ja-JP",
      "ru-RU",
      "fr-FR",
      "es-ES",
    ]);
    for (const locale of locales) {
      expect(isLocale(locale)).toBe(true);
    }
  });

  it("rejects unknown or malformed runtime locale values", () => {
    for (const value of ["en", "en-us", "pl-PL", "", null, undefined, 1, {}]) {
      expect(isLocale(value)).toBe(false);
    }
  });
});
