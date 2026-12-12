import type { SelectedAdminMediaFileQueryVariables } from "../../generated/graphql.ts";
import { mediaGraph } from "./media-graph.ts";
import { parseMediaEntry } from "./media-index.ts";

const operation = /* GraphQL */ `
  query SelectedAdminMediaFile($selector: AdminMediaFileSelector!) {
    adminMediaFile(selector: $selector) {
      id filename alt contentType byteLength width height
    }
  }
`;
const mediaFileKey = ["mediaFile"] as const;
type MediaFileSelector = SelectedAdminMediaFileQueryVariables["selector"];

async function readMediaFile(selector: MediaFileSelector, signal: AbortSignal) {
  const variables: SelectedAdminMediaFileQueryVariables = { selector };
  const { adminMediaFile: value } = await mediaGraph(operation, variables, signal);
  if (value === null) {
    return null;
  }
  const entry = parseMediaEntry(value);
  if (entry.id !== selector.id) {
    throw new Error("Invalid selected media");
  }
  return entry;
}

export { mediaFileKey, readMediaFile };
