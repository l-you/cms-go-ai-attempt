import { describe, expect, it } from "vitest";
import { checkSource, rules } from "./source.ts";

const fileBoundary = 250;
const fileOverflow = 251;
const validUnicodeColumns = 98;
const invalidUnicodeColumns = 99;
const validBlankLines = 78;
const invalidBlankLines = 79;

describe("TypeScript physical source constraints", () => {
  it("accepts 250 physical lines and rejects 251", () => {
    expect(checkSource("example.ts", "\n".repeat(fileBoundary))).toEqual([]);
    expect(checkSource("example.ts", "\n".repeat(fileOverflow))).toEqual([
      { path: "example.ts", line: 1, rule: rules.fileLength, actual: 251, maximum: 250 },
    ]);
  });

  it("counts Unicode scalars instead of bytes or UTF-16 code units", () => {
    expect(checkSource("example.ts", `//${"🙂".repeat(validUnicodeColumns)}\n`)).toEqual([]);
    expect(checkSource("example.ts", `//${"🙂".repeat(invalidUnicodeColumns)}\n`)).toEqual([
      { path: "example.ts", line: 1, rule: rules.lineLength, actual: 101, maximum: 100 },
    ]);
  });

  it("counts the whole function including its declaration and blank lines", () => {
    const start = "function example() {\n";
    expect(checkSource("example.ts", `${start}${"\n".repeat(validBlankLines)}}\n`)).toEqual([]);
    expect(checkSource("example.ts", `${start}${"\n".repeat(invalidBlankLines)}}\n`)).toEqual([
      { path: "example.ts", line: 1, rule: rules.functionLength, actual: 81, maximum: 80 },
    ]);
  });

  it("checks arrow functions and methods using the parser", () => {
    const fixtures = [
      { start: "const example = () => {\n", end: "};\n" },
      { start: "const example = { run() {\n", end: "}};\n" },
    ];
    for (const { start, end } of fixtures) {
      const findings = checkSource("example.ts", `${start}${"\n".repeat(invalidBlankLines)}${end}`);
      expect(findings).toContainEqual({
        path: "example.ts",
        line: 1,
        rule: rules.functionLength,
        actual: 81,
        maximum: 80,
      });
    }
  });

  it("rejects JavaScript source", () => {
    for (const extension of ["js", "jsx", "mjs", "cjs"]) {
      const path = `example.${extension}`;
      expect(checkSource(path, "export const value = 1;\n")).toEqual([
        { path, line: 1, rule: rules.language, actual: 1, maximum: 0 },
      ]);
    }
  });

  it("rejects suppression comments but permits the same text inside a fixture string", () => {
    for (const directive of ["@ts-ignore", "@ts-expect-error", "@ts-nocheck", "biome-ignore"]) {
      expect(checkSource("example.ts", `// ${directive}\n`)).toEqual([
        { path: "example.ts", line: 1, rule: rules.suppression, actual: 1, maximum: 0 },
      ]);
      expect(checkSource("example.ts", `export const fixture = "${directive}";\n`)).toEqual([]);
    }
  });
});
