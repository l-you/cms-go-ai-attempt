import { type ChangeEvent, useCallback, useState } from "react";
import type { Locale } from "../../generated/graphql.ts";
import { uuidV7 } from "./post-list-url.ts";
import type { RelationKind } from "./relation-options.ts";
import { RelationPicker } from "./relation-picker.tsx";

const labels = {
  authors: { group: "Post author filter", id: "Filter by author ID", field: "postsAuthor" },
  tags: { group: "Post tag filter", id: "Filter by tag ID", field: "postsTag" },
};

function PostRelationFilter({
  kind,
  locale,
  initial,
}: Readonly<{
  kind: RelationKind;
  locale: Locale;
  initial: string;
}>) {
  const [value, setValue] = useState(initial);
  const change = useCallback((event: ChangeEvent<HTMLInputElement>) => {
    setValue(event.currentTarget.value);
  }, []);
  const text = labels[kind];
  return (
    <fieldset>
      <legend>{text.group}</legend>
      <label>
        {text.id}
        <input name={text.field} onChange={change} pattern={uuidV7.source} value={value} />
      </label>
      <RelationPicker
        kind={kind}
        locale={locale}
        mode="replace"
        onChange={setValue}
        value={value}
      />
    </fieldset>
  );
}

export { PostRelationFilter };
