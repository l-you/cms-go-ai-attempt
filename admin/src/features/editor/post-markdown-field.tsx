"use client";

import { registerRichText } from "@lexical/rich-text";
import type { LexicalEditor } from "lexical";
import { type ChangeEvent, useCallback, useEffect, useRef, useState } from "react";
import { exportPostMarkdown, loadPostMarkdown } from "./markdown.ts";

type FieldProps = Readonly<{
  value: string;
  onChange: (source: string) => void;
  disabled: boolean;
}>;

const labels = {
  body: "Post body",
  rich: "Use rich text",
  raw: "Use Markdown",
  markdown: "Markdown",
  rawOnly: "This source is available in Markdown mode.",
};

function RichDraft(props: Readonly<{ editor: LexicalEditor; onChange: FieldProps["onChange"] }>) {
  const root = useRef<HTMLDivElement>(null);
  const { editor, onChange } = props;

  useEffect(() => {
    const unregister = registerRichText(editor);
    editor.setRootElement(root.current);
    const unsubscribe = editor.registerUpdateListener(({ dirtyElements, dirtyLeaves }) => {
      if (dirtyElements.size > 0 || dirtyLeaves.size > 0) {
        onChange(exportPostMarkdown(editor));
      }
    });
    return () => {
      unsubscribe();
      editor.setRootElement(null);
      unregister();
    };
  }, [editor, onChange]);

  return <div contentEditable={true} data-slot="post-editor" ref={root} title={labels.body} />;
}

function PostMarkdownField(props: FieldProps) {
  const [editor, setEditor] = useState<LexicalEditor>();
  const [rawOnly, setRawOnly] = useState(false);

  useEffect(() => {
    editor?.setEditable(!props.disabled);
  }, [editor, props.disabled]);

  const showRichText = useCallback(() => {
    const loaded = loadPostMarkdown(props.value);
    if (loaded.mode === "rich") {
      setEditor(loaded.editor);
      setRawOnly(false);
    } else {
      setRawOnly(true);
    }
  }, [props.value]);

  const showMarkdown = useCallback(() => {
    if (editor !== undefined) {
      props.onChange(exportPostMarkdown(editor));
      setEditor(undefined);
    }
  }, [editor, props.onChange]);

  const updateMarkdown = useCallback(
    (event: ChangeEvent<HTMLTextAreaElement>) => {
      props.onChange(event.currentTarget.value);
    },
    [props.onChange],
  );

  return (
    <fieldset disabled={props.disabled}>
      <legend>{labels.body}</legend>
      {editor === undefined && (
        <>
          <button onClick={showRichText} type="button">
            {labels.rich}
          </button>
          <label>
            {labels.markdown}
            <textarea onChange={updateMarkdown} value={props.value} />
          </label>
          {rawOnly === true && <output>{labels.rawOnly}</output>}
        </>
      )}
      {editor !== undefined && (
        <>
          <button onClick={showMarkdown} type="button">
            {labels.raw}
          </button>
          <RichDraft editor={editor} onChange={props.onChange} />
        </>
      )}
    </fieldset>
  );
}

export { PostMarkdownField };
