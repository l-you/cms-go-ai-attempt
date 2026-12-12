"use client";

import { useQuery } from "@tanstack/react-query";
import type { Locale } from "../../generated/graphql.ts";
import { mediaFileKey, readMediaFile } from "./media-file.ts";
import { MediaPreview } from "./media-preview.tsx";

function MediaReference({ id, locale }: Readonly<{ id: string | null; locale: Locale }>) {
  const file = useQuery({
    queryKey: [...mediaFileKey, { id, locale }],
    queryFn: ({ signal }) => (id === null ? null : readMediaFile({ id, locale }, signal)),
    enabled: id !== null,
    retry: false,
  });
  if (id === null) {
    return <p>No media selected.</p>;
  }
  if (file.isError) {
    return <p role="alert">Selected media is unavailable.</p>;
  }
  if (file.data === undefined) {
    return <output>Loading selected media…</output>;
  }
  if (file.data === null) {
    return <p>Selected media is no longer in the library.</p>;
  }
  const { filename, alt, contentType, byteLength, width, height } = file.data;
  return (
    <div data-slot="media-reference">
      <p>{filename}</p>
      <p>{alt ?? "No translation"}</p>
      <p>{`${contentType} · ${width} × ${height} · ${byteLength} bytes`}</p>
      <MediaPreview key={id} media={file.data} />
    </div>
  );
}

export { MediaReference };
