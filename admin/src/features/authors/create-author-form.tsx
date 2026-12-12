"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type ChangeEvent, type SubmitEvent, useCallback, useRef, useState } from "react";
import type { CreateAuthorInput, Locale } from "../../generated/graphql.ts";
import { type LocaleRegistry, useLocaleRegistry } from "../links/locale-registry.ts";
import { AuthorCreationFields } from "./author-creation-fields.tsx";
import { type AuthorCreationResult, createAuthor } from "./create-author.ts";

const messages = {
  created: "Author created.",
  invalid: "Check the linked user, slug, language, name, biography and avatar.",
  "slug-taken": "This author slug already exists.",
  reference: "The linked user or selected avatar is no longer available.",
  denied: "Your session cannot create authors. Sign in with an authorized account.",
  conflict: "This command conflicts with an earlier request.",
  unknown: "Creation outcome unknown. Retry the same author command.",
};

function readAuthorInput(form: HTMLFormElement, locale: Locale, avatarId: string | null) {
  const data = new FormData(form);
  const userId = data.get("user");
  const slug = data.get("slug");
  const name = data.get("name");
  const bio = data.get("bio");
  if (
    typeof userId === "string" &&
    typeof slug === "string" &&
    typeof name === "string" &&
    typeof bio === "string"
  ) {
    return {
      commandId: crypto.randomUUID(),
      userId: userId.trim(),
      slug,
      locale,
      name,
      bio: bio === "" ? null : bio,
      avatarId,
    };
  }
  return null;
}

function useAuthorCreation(registry: LocaleRegistry) {
  const cache = useQueryClient();
  const [locale, setLocale] = useState(registry.defaultCode);
  const [avatar, setAvatar] = useState<string | null>(null);
  const [result, setResult] = useState<AuthorCreationResult | null>(null);
  const [busy, setBusy] = useState(false);
  const pending = useRef<CreateAuthorInput | null>(null);
  const active = useRef<boolean>(false);
  const changeLocale = useCallback(
    (event: ChangeEvent<HTMLSelectElement>) => {
      const option = registry.options.find(({ code }) => code === event.currentTarget.value);
      if (option !== undefined) {
        setLocale(option.code);
      }
    },
    [registry],
  );
  const submit = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (active.current) {
        return;
      }
      const form = event.currentTarget;
      const input = pending.current ?? readAuthorInput(form, locale, avatar);
      if (input === null) {
        setResult({ kind: "invalid" });
        return;
      }
      pending.current = input;
      active.current = true;
      setBusy(true);
      const outcome = await createAuthor(input);
      if (outcome.kind !== "unknown") {
        pending.current = null;
      }
      if (outcome.kind === "created") {
        form.reset();
        setAvatar(null);
        setLocale(registry.defaultCode);
        await cache.invalidateQueries({ queryKey: ["sharedRelationChoices", "authors"] });
      }
      setResult(outcome);
      setBusy(false);
      active.current = false;
    },
    [avatar, cache, locale, registry.defaultCode],
  );
  return { locale, avatar, result, busy, changeLocale, setAvatar, submit };
}

function AuthorCreationForm({ registry }: Readonly<{ registry: LocaleRegistry }>) {
  const state = useAuthorCreation(registry);
  const retry = state.result?.kind === "unknown";
  return (
    <section aria-label="New author">
      <h2>New author</h2>
      <form aria-label="Create author" data-slot="post-form" onSubmit={state.submit}>
        <AuthorCreationFields
          registry={registry}
          locale={state.locale}
          avatar={state.avatar}
          locked={state.busy || retry}
          onLocale={state.changeLocale}
          onAvatar={state.setAvatar}
        />
        <button disabled={state.busy} type="submit">
          {retry ? "Retry author creation" : "Create author"}
        </button>
        {state.result !== null && <output>{messages[state.result.kind]}</output>}
        {state.result?.kind === "created" && <p>{`Author ID: ${state.result.authorId}`}</p>}
      </form>
    </section>
  );
}

function CreateAuthorForm() {
  const registry = useLocaleRegistry();
  if (registry.data !== undefined) {
    return <AuthorCreationForm registry={registry.data} />;
  }
  return null;
}

export { CreateAuthorForm };
