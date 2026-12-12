import {
  $convertFromMarkdownString,
  $convertToMarkdownString,
  TRANSFORMERS,
} from "@lexical/markdown";
import { createEditor, type LexicalEditor } from "lexical";

const postMarkdownNodes = [
  ...new Set(
    TRANSFORMERS.flatMap((transformer) => {
      if ("dependencies" in transformer) {
        return transformer.dependencies;
      }

      return [];
    }),
  ),
];

type PostMarkdown = { mode: "rich"; editor: LexicalEditor } | { mode: "raw"; source: string };

const html = /<\/?[a-z][a-z0-9-]*(?:[\s/>])|<!(?:--|[a-z])|<\?/iu;
const tableDivider = /^\s*\|?\s*:?-+:?\s*\|\s*:?-+:?/mu;

export function loadPostMarkdown(source: string): PostMarkdown {
  if (html.test(source) || tableDivider.test(source)) {
    return { mode: "raw", source };
  }

  const editor = createEditor({ nodes: postMarkdownNodes });
  editor.update(() => $convertFromMarkdownString(source, TRANSFORMERS, undefined, true), {
    discrete: true,
  });

  if (exportPostMarkdown(editor) === source) {
    return { mode: "rich", editor };
  }

  return { mode: "raw", source };
}

export function exportPostMarkdown(editor: LexicalEditor): string {
  return editor
    .getEditorState()
    .read(() => $convertToMarkdownString(TRANSFORMERS, undefined, true));
}
