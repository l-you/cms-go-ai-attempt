"use client";

import { type SubmitEvent, useCallback } from "react";
import type { LocaleRegistry } from "../links/locale-registry.ts";
import type { DraftSelector } from "./post-draft.ts";

function DraftOpenForm({
  error,
  loading,
  openDraft,
  registry,
}: Readonly<{
  error: string;
  loading: boolean;
  openDraft: (selector: DraftSelector) => Promise<void>;
  registry: LocaleRegistry;
}>) {
  const open = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      const fields = new FormData(event.currentTarget);
      const postId = fields.get("postId");
      const code = registry.options.find((option) => option.code === fields.get("locale"))?.code;
      if (typeof postId === "string" && code !== undefined) {
        await openDraft({ postId: postId.trim().toLowerCase(), locale: code });
      }
    },
    [openDraft, registry],
  );
  return (
    <form data-slot="post-form" onSubmit={open}>
      <label>
        Post ID <input name="postId" required={true} />
      </label>
      <label>
        Draft language
        <select defaultValue={registry.defaultCode} name="locale">
          {registry.options.map(({ code, displayName }) => (
            <option key={code} value={code}>
              {displayName}
            </option>
          ))}
        </select>
      </label>
      <button disabled={loading} type="submit">
        Open draft
      </button>
      {error !== "" && <output>{error}</output>}
    </form>
  );
}

export { DraftOpenForm };
