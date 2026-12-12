import { type ChangeEvent, useCallback } from "react";
import type { Locale } from "../../generated/graphql.ts";
import { MediaPicker } from "../media/media-picker.tsx";
import type { DraftFields } from "./post-draft.ts";
import { PostMarkdownField } from "./post-markdown-field.tsx";

const labels = {
  title: "Draft title",
  slug: "Draft slug",
  seoTitle: "SEO title",
  seoDescription: "SEO description",
};
const titleLimit = 100;

function DraftFieldsEditor({
  fields,
  locale,
  locked,
  onChange,
}: Readonly<{
  fields: DraftFields;
  locale: Locale;
  locked: boolean;
  onChange: (fields: Partial<DraftFields>) => void;
}>) {
  const changeMedia = useCallback(
    (seoMediaId: string | null) => onChange({ seoMediaId }),
    [onChange],
  );
  const changeMarkdown = useCallback((markdown: string) => onChange({ markdown }), [onChange]);
  const changeText = useCallback(
    (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
      const { name, value } = event.currentTarget;
      if (name === "title" || name === "slug") {
        onChange({ [name]: value });
      } else if (name === "seoTitle" || name === "seoDescription") {
        onChange({ [name]: value === "" ? null : value });
      }
    },
    [onChange],
  );

  return (
    <fieldset data-slot="post-form" disabled={locked}>
      <label>
        {labels.title}
        <input maxLength={titleLimit} name="title" onChange={changeText} value={fields.title} />
      </label>
      <label>
        {labels.slug}
        <input name="slug" onChange={changeText} value={fields.slug} />
      </label>
      <label>
        {labels.seoTitle}
        <input name="seoTitle" onChange={changeText} value={fields.seoTitle ?? ""} />
      </label>
      <label>
        {labels.seoDescription}
        <textarea name="seoDescription" onChange={changeText} value={fields.seoDescription ?? ""} />
      </label>
      <MediaPicker
        label="SEO image"
        locale={locale}
        value={fields.seoMediaId}
        disabled={locked}
        onChange={changeMedia}
      />
      <PostMarkdownField disabled={locked} onChange={changeMarkdown} value={fields.markdown} />
    </fieldset>
  );
}

export { DraftFieldsEditor };
