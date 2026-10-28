import { describe, expect, it } from "vitest";
import { checkSource, rules } from "./source.ts";

describe("parser-aware suppression detection", () => {
  it("does not classify template-literal content as comments after interpolation", () => {
    const expression = "value";
    const source = `const value = 1; const fixture = \`prefix \${${expression}} // @ts-ignore\`;\n`;
    expect(checkSource("example.ts", source)).toEqual([]);
  });

  it("finds leading, trailing, nested and final comments without duplicate findings", () => {
    const snippets = [
      "// @ts-ignore\nconst value = 1;\n",
      "const value = 1; // @ts-ignore\n",
      "function example() { /* @ts-ignore */ return 1; }\n",
      "const value = 1;\n// @ts-ignore\n",
    ];
    for (const source of snippets) {
      const findings = checkSource("example.ts", source);
      expect(findings).toHaveLength(1);
      expect(findings[0]?.rule).toBe(rules.suppression);
    }
  });
});
