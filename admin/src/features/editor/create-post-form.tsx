"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useCallback, useId, useRef, useState } from "react";
import type { CreatePostInput } from "../../generated/graphql.ts";
import { type LocaleRegistry, useLocaleRegistry } from "../links/locale-registry.ts";
import { type CreatePostOutcome, createPost } from "./create-post.ts";
import { postListKey } from "./post-list.ts";
import { PostMarkdownField } from "./post-markdown-field.tsx";

const messages: Readonly<Record<CreatePostOutcome, string>> = {
  created: "Post draft created.",
  "slug-taken": "This slug is already reserved in the selected language.",
  rejected: "Draft rejected. Check the author ID, language, slug and content.",
  unavailable: "Creation outcome unknown. Retry the same command.",
};

const labels = {
  heading: "New post",
  language: "Language",
  title: "Post title",
  slug: "Post slug",
  author: "Author ID",
  submit: "Create draft",
  retry: "Retry creation",
};

function PostFields(props: Readonly<{ registry: LocaleRegistry }>) {
  const { registry } = props;
  const cache = useQueryClient();
  const headingId = useId();
  const [markdown, setMarkdown] = useState("");
  const [editorKey, setEditorKey] = useState(0);
  const [outcome, setOutcome] = useState<CreatePostOutcome | undefined>(undefined);
  const [busy, setBusy] = useState(false);
  const pending = useRef<CreatePostInput | undefined>(undefined);
  const inFlight = useRef<boolean>(false);

  const submit = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (inFlight.current) {
        return;
      }

      const form = event.currentTarget;
      const input = pending.current ?? readPostInput(form, registry, markdown);
      if (input === undefined) {
        setOutcome("rejected");
        return;
      }

      pending.current = input;
      inFlight.current = true;
      setBusy(true);
      const result = await createPost(input);
      if (result !== "unavailable") {
        pending.current = undefined;
      }
      if (result === "created") {
        form.reset();
        setMarkdown("");
        setEditorKey((previous) => previous + 1);
        await cache.invalidateQueries({ queryKey: postListKey });
      }
      setOutcome(result);
      setBusy(false);
      inFlight.current = false;
    },
    [cache, markdown, registry],
  );

  const locked = busy || outcome === "unavailable";
  return (
    <section aria-labelledby={headingId}>
      <h2 id={headingId}>{labels.heading}</h2>
      <form data-slot="post-form" onSubmit={submit}>
        <fieldset disabled={locked}>
          <PostLanguageField registry={registry} />
          <label>
            {labels.title} <input maxLength={100} name="title" />
          </label>
          <label>
            {labels.slug} <input name="slug" required={true} />
          </label>
          <label>
            {labels.author} <input name="authorId" required={true} />
          </label>
          <PostMarkdownField
            disabled={locked}
            key={editorKey}
            onChange={setMarkdown}
            value={markdown}
          />
        </fieldset>
        <button disabled={busy} type="submit">
          {outcome === "unavailable" && labels.retry}
          {outcome !== "unavailable" && labels.submit}
        </button>
        {outcome !== undefined && <output>{messages[outcome]}</output>}
      </form>
    </section>
  );
}

function PostLanguageField({ registry }: Readonly<{ registry: LocaleRegistry }>) {
  return (
    <label>
      {labels.language}{" "}
      <select defaultValue={registry.defaultCode} name="locale">
        {registry.options.map((option) => (
          <option key={option.code} value={option.code}>
            {option.displayName}
          </option>
        ))}
      </select>
    </label>
  );
}

function readPostInput(
  form: HTMLFormElement,
  registry: LocaleRegistry,
  markdown: string,
): CreatePostInput | undefined {
  const fields = new FormData(form);
  const title = fields.get("title");
  const slug = fields.get("slug");
  const author = fields.get("authorId");
  const locale = registry.options.find((option) => option.code === fields.get("locale"));
  if (
    typeof title === "string" &&
    typeof slug === "string" &&
    typeof author === "string" &&
    locale !== undefined
  ) {
    return {
      commandId: crypto.randomUUID(),
      title,
      slug,
      authorIds: [author.trim()],
      tagIds: [],
      locale: locale.code,
      markdown,
    };
  }
}

function CreatePostForm() {
  const registry = useLocaleRegistry();
  if (registry.data !== undefined) {
    return <PostFields registry={registry.data} />;
  }
  return null;
}

export { CreatePostForm };
