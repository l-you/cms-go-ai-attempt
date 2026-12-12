"use client";

import Image from "next/image";
import { useCallback, useEffect, useRef, useState } from "react";
import type { MediaEntry } from "./media-index.ts";
import type { PreviewGrant } from "./media-preview-grant.ts";
import { readMediaPreview } from "./read-media-preview.ts";
import "./media-preview.css";

type PreviewState =
  | Readonly<{ kind: "idle" | "loading" | "failed" | "missing" | "unavailable" }>
  | Readonly<{ kind: "ready" | "loaded"; grant: PreviewGrant }>;
const messages = {
  idle: "",
  loading: "Requesting image…",
  ready: "Loading image…",
  loaded: "Image loaded.",
  failed: "Image could not be loaded. Request a fresh image URL.",
  missing: "Image is no longer available.",
  unavailable: "Image preview is unavailable. Try again.",
};
const actions = {
  idle: "Preview image",
  loading: "Requesting image…",
  ready: "Refresh image",
  loaded: "Refresh image",
  failed: "Retry image",
  missing: "Retry image",
  unavailable: "Retry image",
};

function useMediaPreview(id: string) {
  const [state, setState] = useState<PreviewState>({ kind: "idle" });
  const active = useRef<AbortController | null>(null);
  useEffect(() => () => active.current?.abort(), []);
  const show = useCallback(async () => {
    if (active.current !== null) {
      return;
    }
    const controller = new AbortController();
    active.current = controller;
    setState({ kind: "loading" });
    try {
      const grant = await readMediaPreview(id, controller.signal);
      if (!controller.signal.aborted) {
        setState(grant === null ? { kind: "missing" } : { kind: "ready", grant });
      }
    } catch {
      if (!controller.signal.aborted) {
        setState({ kind: "unavailable" });
      }
    } finally {
      if (active.current === controller) {
        active.current = null;
      }
    }
  }, [id]);
  const loaded = useCallback(
    () =>
      setState((current) =>
        current.kind === "ready" ? { kind: "loaded", grant: current.grant } : current,
      ),
    [],
  );
  const failed = useCallback(() => setState({ kind: "failed" }), []);
  return { state, show, loaded, failed };
}

function MediaPreview({ media }: Readonly<{ media: MediaEntry }>) {
  const { state, show, loaded, failed } = useMediaPreview(media.id);
  return (
    <div data-slot="media-preview">
      <button disabled={state.kind === "loading"} onClick={show} type="button">
        {actions[state.kind]}
      </button>
      {(state.kind === "ready" || state.kind === "loaded") && (
        <Image
          alt={media.alt ?? media.filename}
          crossOrigin="anonymous"
          height={media.height}
          loading="eager"
          onError={failed}
          onLoad={loaded}
          referrerPolicy="no-referrer"
          src={state.grant.url}
          unoptimized={true}
          width={media.width}
        />
      )}
      <output>{messages[state.kind]}</output>
    </div>
  );
}

export { MediaPreview };
