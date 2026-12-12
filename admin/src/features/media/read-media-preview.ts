import type { MediaPreviewDownloadQueryVariables } from "../../generated/graphql.ts";
import { mediaGraph } from "./media-graph.ts";
import { type PreviewGrant, parsePreviewGrant } from "./media-preview-grant.ts";

const operation = /* GraphQL */ `
  query MediaPreviewDownload($selector: MediaDownloadSelector!) {
    mediaDownload(selector: $selector) { url expiresAt }
  }
`;

async function readMediaPreview(id: string, signal: AbortSignal): Promise<PreviewGrant | null> {
  const variables: MediaPreviewDownloadQueryVariables = { selector: { id } };
  const data = await mediaGraph(operation, variables, signal);
  return parsePreviewGrant(data["mediaDownload"], Date.now());
}

export { readMediaPreview };
