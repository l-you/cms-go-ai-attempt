"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect } from "react";
import { mediaPageKey } from "./media-index.ts";
import { readUploadStatus, type UploadStatus } from "./upload-protocol.ts";

const pollIntervalMs = 1000;
const labels = {
  WAITING_FOR_UPLOAD: "Waiting for the file transfer.",
  VERIFYING: "Verifying the image…",
  READY: "Media is ready.",
  FAILED: "Image verification failed. Start a new upload.",
  EXPIRED: "This upload expired. Start a new upload.",
  unavailable: "Upload status is unavailable.",
  retry: "Retry status",
};

function UploadProgress(props: Readonly<{ uploadId: string }>) {
  const { uploadId } = props;
  const cache = useQueryClient();
  const progress = useQuery<UploadStatus>({
    queryKey: ["mediaUpload", uploadId],
    queryFn: ({ signal }) => readUploadStatus(uploadId, signal),
    retry: false,
    refetchInterval: (query) =>
      query.state.data?.state === "VERIFYING" || query.state.data?.state === "WAITING_FOR_UPLOAD"
        ? pollIntervalMs
        : false,
  });
  const retry = useCallback(() => progress.refetch(), [progress]);
  const readyId = progress.data?.state === "READY" ? progress.data.mediaId : null;
  useEffect(() => {
    if (readyId !== null) {
      cache.invalidateQueries({ queryKey: mediaPageKey });
    }
  }, [cache, readyId]);
  if (progress.isError) {
    return (
      <div>
        <p role="alert">{labels.unavailable}</p>
        <button onClick={retry} type="button">
          {labels.retry}
        </button>
      </div>
    );
  }
  return (
    <output>
      {progress.data === undefined ? "Checking upload…" : labels[progress.data.state]}
    </output>
  );
}

export { UploadProgress };
