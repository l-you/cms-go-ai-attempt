"use client";

import { useQuery } from "@tanstack/react-query";
import { useId } from "react";
import { readTagDetail, type TagDetail, type TagSelector } from "./tag-detail.ts";
import { TagEditForm } from "./tag-edit-form.tsx";

const labels = {
  heading: "Tag details",
  close: "Close tag details",
  loading: "Loading tag details…",
  unavailable: "Tag details are unavailable.",
  missing: "This tag was not found.",
  missingTitle: "No translation",
  active: "Active",
  retired: "Retired",
};
function TagFields(props: Readonly<{ tag: TagDetail; selector: TagSelector }>) {
  const { tag, selector } = props;
  const { translation } = tag;
  let state = labels.active;
  if (tag.retired) {
    state = labels.retired;
  }
  return (
    <div>
      <p>{tag.identifier}</p>
      <p>{state}</p>
      <p>{`Shared version ${tag.head.version}`}</p>
      <p>{translation?.title ?? labels.missingTitle}</p>
      {translation !== null && <p>{`Translation version ${translation.head.version}`}</p>}
      {!tag.retired && (
        <>
          <TagEditForm
            selector={selector}
            scope="identifier"
            head={tag.head}
            value={tag.identifier}
          />
          <TagEditForm
            selector={selector}
            scope="translation"
            head={translation?.head ?? null}
            value={translation?.title ?? ""}
          />
        </>
      )}
    </div>
  );
}
function TagDetails(props: Readonly<{ selector: TagSelector; close: () => void }>) {
  const { selector, close } = props;
  const heading = useId();
  const detail = useQuery({
    queryKey: ["tag", selector.id, selector.locale],
    queryFn: ({ signal }) => readTagDetail(selector, signal),
    retry: false,
  });
  let message = labels.loading;
  if (detail.isError) {
    message = labels.unavailable;
  } else if (detail.data === null) {
    message = labels.missing;
  }
  let content = <output>{message}</output>;
  if (detail.data !== undefined && detail.data !== null) {
    content = (
      <TagFields key={selector.id + selector.locale} tag={detail.data} selector={selector} />
    );
  }
  return (
    <section aria-labelledby={heading}>
      <h3 id={heading}>{labels.heading}</h3>
      {content}
      <button onClick={close} type="button">
        {labels.close}
      </button>
    </section>
  );
}

export { TagDetails };
