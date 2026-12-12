"use client";

import { type SubmitEvent, useCallback, useEffect, useRef, useState } from "react";
import { uuidV7 } from "../editor/post-list-url.ts";
import type { LocaleRegistry } from "../links/locale-registry.ts";
import {
  createUploadAttempt,
  type UploadAttempt,
  type UploadResult,
  type UploadStage,
} from "./upload-attempt.ts";
import { UploadFields } from "./upload-fields.tsx";
import { UploadProgress } from "./upload-progress.tsx";

const labels = {
  title: "Upload media",
  submit: "Upload image",
  retry: "Retry upload",
  reset: "New upload",
  invalid: "Choose a PNG, JPEG, WebP or GIF image up to 20 MiB and enter alternative text.",
  unknown: "Upload outcome unknown. Retry the same file.",
  declaring: "Preparing upload…",
  uploading: "Uploading image…",
  finalizing: "Confirming upload…",
};

function observeUpload(uploadId: string | null) {
  const url = new URL(globalThis.location.href);
  if (uploadId === null) {
    url.searchParams.delete("upload");
  } else {
    url.searchParams.set("upload", uploadId);
  }
  globalThis.history.replaceState(globalThis.history.state, "", url);
}

function readAttempt(form: HTMLFormElement, registry: LocaleRegistry): UploadAttempt | null {
  const values = new FormData(form);
  const file = values.get("file");
  const alt = values.get("alt");
  const description = values.get("description");
  const caption = values.get("caption");
  const locale = registry.options.find(({ code }) => code === values.get("locale"))?.code;
  if (
    !(file instanceof File) ||
    typeof alt !== "string" ||
    alt.trim() === "" ||
    typeof description !== "string" ||
    typeof caption !== "string" ||
    locale === undefined
  ) {
    return null;
  }
  return createUploadAttempt(file, {
    locale,
    alt,
    description: description === "" ? null : description,
    caption: caption === "" ? null : caption,
  });
}

function uploadMessage(result: UploadResult): string {
  if (result.kind === "unknown") {
    return labels.unknown;
  }
  if (result.kind === "rejected") {
    switch (result.code) {
      case "EXPIRED":
        return "This upload expired. Start a new upload.";
      case "UNAUTHENTICATED":
        return "Your session ended. Sign in again.";
      case "FORBIDDEN":
        return "You do not have permission to upload media.";
      case "UNAVAILABLE":
        return labels.unknown;
      case "OBJECT_MISSING":
      case "OBJECT_MISMATCH":
        return "The stored file does not match this upload. Start a new upload.";
      default:
        return "Upload was rejected. Check the file, language and text, then start a new upload.";
    }
  }
  return "";
}

function useUploadForm(registry: LocaleRegistry) {
  const pending = useRef<UploadAttempt | null>(null);
  const active = useRef<AbortController | null>(null);
  const [uploadId, setUploadId] = useState<string | null>(null);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [formKey, setFormKey] = useState(0);
  useEffect(() => {
    const restored = new URL(globalThis.location.href).searchParams.get("upload");
    if (restored !== null && uuidV7.test(restored)) {
      setUploadId(restored);
    }
    return () => active.current?.abort();
  }, []);
  const stage = useCallback((value: UploadStage) => setMessage(labels[value]), []);
  const submit = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (active.current !== null) {
        return;
      }
      const attempt = pending.current ?? readAttempt(event.currentTarget, registry);
      if (attempt === null) {
        setMessage(labels.invalid);
        return;
      }
      pending.current = attempt;
      const controller = new AbortController();
      active.current = controller;
      setBusy(true);
      const result = await attempt.run(controller.signal, stage);
      if (controller.signal.aborted) {
        return;
      }
      active.current = null;
      setBusy(false);
      setMessage(uploadMessage(result));
      if (result.kind === "accepted") {
        setUploadId(result.uploadId);
        observeUpload(result.uploadId);
      }
    },
    [registry, stage],
  );
  const reset = useCallback(() => {
    pending.current = null;
    setUploadId(null);
    setMessage("");
    setFormKey((key) => key + 1);
    observeUpload(null);
  }, []);
  return {
    submit,
    reset,
    uploadId,
    message,
    busy,
    formKey,
    locked: pending.current !== null || uploadId !== null,
  };
}

function UploadForm(props: Readonly<{ registry: LocaleRegistry }>) {
  const state = useUploadForm(props.registry);
  return (
    <section aria-label={labels.title} data-slot="media-upload">
      <h2>{labels.title}</h2>
      <form key={state.formKey} data-slot="media-upload-form" method="post" onSubmit={state.submit}>
        <UploadFields registry={props.registry} locked={state.locked} />
        {state.uploadId === null && (
          <button disabled={state.busy} type="submit">
            {state.locked ? labels.retry : labels.submit}
          </button>
        )}
        {state.locked === true && (
          <button disabled={state.busy} onClick={state.reset} type="button">
            {labels.reset}
          </button>
        )}
      </form>
      {state.uploadId === null && <output>{state.message}</output>}
      {state.uploadId !== null && <UploadProgress uploadId={state.uploadId} />}
    </section>
  );
}

export { UploadForm };
