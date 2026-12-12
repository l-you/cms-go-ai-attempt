import { describe, expect, it } from "vitest";

import { exportPostMarkdown, loadPostMarkdown } from "./markdown.ts";

describe("post Markdown", () => {
  it("round-trips supported formatting and canonical destinations", () => {
    const source = [
      "# Heading",
      "",
      "**bold** and *italic* and ~~strike~~ and `code`",
      "",
      "[External](external_link://019aa8f1-0000-7000-8000-000000000011)",
      "",
      `[Internal](micro_post://${"019aa8f1-0000-7000-8000-000000000012"})`,
      "",
      "[Web](https://example.com/path)",
    ].join("\n");
    const loaded = loadPostMarkdown(source);
    expect(loaded.mode).toBe("rich");
    if (loaded.mode === "rich") {
      const serialized = exportPostMarkdown(loaded.editor);
      expect(serialized).toBe(source);

      const reloaded = loadPostMarkdown(serialized);
      expect(reloaded.mode).toBe("rich");
      if (reloaded.mode === "rich") {
        expect(reloaded.editor.getEditorState().toJSON()).toEqual(
          loaded.editor.getEditorState().toJSON(),
        );
      }
    }
  });

  it.each([
    ["<details>", "raw HTML", "</details>"].join("\n"),
    "| Name | Value |\n| --- | --- |\n| A | B |",
  ])("keeps unsupported source available byte for byte (%s)", (source) => {
    expect(loadPostMarkdown(source)).toEqual({ mode: "raw", source });
  });
});
