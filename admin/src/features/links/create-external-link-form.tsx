"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useCallback, useId, useRef, useState } from "react";
import type { CreateExternalLinkInput } from "../../generated/graphql.ts";
import { createExternalLink, type LinkCreationResult } from "./create-external-link.ts";
import { pageKey } from "./external-link-index.ts";
import { type LocaleRegistry, useLocaleRegistry } from "./locale-registry.ts";

const labels = { heading: "External links", url: "HTTPS URL", locale: "Language", title: "Title" };
function creationMessage(result: LinkCreationResult): string {
  const { __typename: type } = result;
  if (type === "ExternalLinkCreated") {
    return "External link created.";
  }
  if (type === "Unavailable") {
    return "Creation outcome unknown. Retry the same command.";
  }
  if (type === "CommandConflict") {
    return "This command conflicts with a previous request.";
  }
  if (type === "ExternalLinkCreationRejected") {
    switch (result.code) {
      case "TARGET_URL_TAKEN":
        return "This URL already exists.";
      case "UNAUTHENTICATED":
        return "Your session ended. Sign in again.";
      default:
        return "You do not have permission to create external links.";
    }
  }
  return "The link could not be created. Check the URL, language and title.";
}

function readCommand(
  form: HTMLFormElement,
  registry: LocaleRegistry,
): CreateExternalLinkInput | undefined {
  const fields = new FormData(form);
  const targetUrl = fields.get("targetUrl");
  const title = fields.get("title");
  const option = registry.options.find(({ code }) => code === fields.get("locale"));
  if (typeof targetUrl === "string" && typeof title === "string" && option !== undefined) {
    return { commandId: crypto.randomUUID(), targetUrl, title, locale: option.code };
  }
}

function ExternalLinkFields(props: Readonly<{ registry: LocaleRegistry }>) {
  const { registry } = props;
  const cache = useQueryClient();
  const headingId = useId();
  const [result, setResult] = useState<LinkCreationResult>();
  const [busy, setBusy] = useState(false);
  const pending = useRef<CreateExternalLinkInput | undefined>(undefined);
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
      const outcome = await createExternalLink(command);
      if (outcome.__typename !== "Unavailable") {
        pending.current = undefined;
      }
      if (outcome.__typename === "ExternalLinkCreated") {
        form.reset();
        await cache.invalidateQueries({ queryKey: pageKey });
      }
      setResult(outcome);
      setBusy(false);
      inFlight.current = false;
    },
    [cache, registry],
  );

  const retry = result?.__typename === "Unavailable";
  let button = "Create external link";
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
            <input name="targetUrl" required={true} type="url" />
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

function CreateExternalLinkForm() {
  const registry = useLocaleRegistry();
  if (registry.data !== undefined) {
    return <ExternalLinkFields registry={registry.data} />;
  }
  let message = "Loading languages…";
  if (registry.isError) {
    message = "Languages are unavailable. Reload the page to try again.";
  }
  return <output>{message}</output>;
}

export { CreateExternalLinkForm };
