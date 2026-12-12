"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useCallback, useId, useRef, useState } from "react";
import { Card, CardContent } from "../../components/ui/card.tsx";
import type { CreateTagInput } from "../../generated/graphql.ts";
import { type LocaleRegistry, useLocaleRegistry } from "../links/locale-registry.ts";
import { createTag, type TagCreationResult } from "./create-tag.ts";
import { invalidateTag } from "./tag-cache.ts";

const labels = {
  heading: "Create tag",
  url: "Tag identifier",
  locale: "Tag language",
  title: "Tag title",
};
function creationMessage(result: TagCreationResult): string {
  const { __typename: type } = result;
  if (type === "TagCreated") {
    return "Tag created.";
  }
  if (type === "Unavailable") {
    return "Creation outcome unknown. Retry the same command.";
  }
  if (type === "CommandConflict") {
    return "This command conflicts with a previous request.";
  }
  if (type === "TagCreationRejected") {
    switch (result.code) {
      case "IDENTIFIER_TAKEN":
        return "This tag identifier already exists.";
      case "UNAUTHENTICATED":
        return "Your session ended. Sign in again.";
      default:
        return "You do not have permission to create tags.";
    }
  }
  return "The tag could not be created. Check the identifier, language and title.";
}

function readCommand(form: HTMLFormElement, registry: LocaleRegistry): CreateTagInput | undefined {
  const fields = new FormData(form);
  const identifier = fields.get("identifier");
  const title = fields.get("title");
  const option = registry.options.find(({ code }) => code === fields.get("locale"));
  if (typeof identifier === "string" && typeof title === "string" && option !== undefined) {
    return { commandId: crypto.randomUUID(), identifier, title, locale: option.code };
  }
}

function TagFields(props: Readonly<{ registry: LocaleRegistry }>) {
  const { registry } = props;
  const cache = useQueryClient();
  const headingId = useId();
  const [result, setResult] = useState<TagCreationResult>();
  const [busy, setBusy] = useState(false);
  const pending = useRef<CreateTagInput | undefined>(undefined);
  const inFlight = useRef<boolean>(false);

  const submit = useCallback(
    async (event: SubmitEvent<HTMLFormElement>): Promise<void> => {
      event.preventDefault();
      if (inFlight.current) {
        return;
      }
      const form = event.currentTarget;
      const command = pending.current ?? readCommand(form, registry);
      if (command === undefined) {
        return;
      }

      pending.current = command;
      inFlight.current = true;
      setBusy(true);
      const outcome = await createTag(command);
      if (outcome.__typename !== "Unavailable") {
        pending.current = undefined;
      }
      if (outcome.__typename === "TagCreated") {
        form.reset();
        await invalidateTag(cache, outcome.tagId);
      }
      setResult(outcome);
      setBusy(false);
      inFlight.current = false;
    },
    [cache, registry],
  );

  const retry = result?.__typename === "Unavailable";
  let button = "Create tag";
  if (retry) {
    button = "Retry creation";
  }

  return (
    <section aria-labelledby={headingId}>
      <h2 id={headingId}>{labels.heading}</h2>
      <form method="post" onSubmit={submit}>
        <fieldset disabled={busy || retry}>
          <label>
            {labels.url}
            <input name="identifier" required={true} type="text" />
          </label>
          <label>
            {labels.locale}
            <select defaultValue={registry.defaultCode} name="locale" required={true}>
              <LocaleOptions registry={registry} />
            </select>
          </label>
          <label>
            {labels.title}
            <input name="title" required={true} type="text" />
          </label>
        </fieldset>
        <button disabled={busy} type="submit">
          {button}
        </button>
        {result !== undefined && <output>{creationMessage(result)}</output>}
      </form>
    </section>
  );
}

function LocaleOptions(props: Readonly<{ registry: LocaleRegistry }>) {
  const options = props.registry.options.map(({ code, displayName }) => (
    <option key={code} value={code}>
      {displayName}
    </option>
  ));
  return <>{options}</>;
}

function CreateTagForm() {
  const registry = useLocaleRegistry();
  if (registry.data !== undefined) {
    return (
      <Card>
        <CardContent>
          <TagFields registry={registry.data} />
        </CardContent>
      </Card>
    );
  }
  let message = "Loading languages…";
  if (registry.isError) {
    message = "Languages are unavailable. Reload the page to try again.";
  }
  return <output>{message}</output>;
}

export { CreateTagForm };
