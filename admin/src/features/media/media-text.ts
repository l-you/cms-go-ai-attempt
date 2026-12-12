import type { MediaTextScope, ReadAdminMediaTextQuery } from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { uuidV7 } from "../editor/post-list-url.ts";
import { mediaGraph } from "./media-graph.ts";

const operation = /* GraphQL */ `
  query ReadAdminMediaText($scope: MediaTextScope!) {
    adminMediaText(scope: $scope) { head { revisionId version } alt description caption }
  }
`;
const versionPattern = /^[1-9][0-9]{0,18}$/u;
const mediaTextKey = ["mediaText"] as const;
type MediaTextDetail = NonNullable<ReadAdminMediaTextQuery["adminMediaText"]>;
type MediaTextHead = MediaTextDetail["head"];

function parseMediaHead(value: unknown): MediaTextHead {
  if (isObject(value)) {
    const { revisionId, version } = value;
    if (
      typeof revisionId === "string" &&
      uuidV7.test(revisionId) &&
      typeof version === "string" &&
      versionPattern.test(version)
    ) {
      return { revisionId, version };
    }
  }
  throw new Error("Invalid media revision head");
}

async function readMediaText(
  scope: MediaTextScope,
  signal: AbortSignal,
): Promise<MediaTextDetail | null> {
  const { adminMediaText: value } = await mediaGraph(operation, { scope }, signal);
  if (value === null) {
    return null;
  }
  if (isObject(value)) {
    const { head, alt, description, caption } = value;
    if (
      typeof alt === "string" &&
      (description === null || typeof description === "string") &&
      (caption === null || typeof caption === "string")
    ) {
      return { head: parseMediaHead(head), alt, description, caption };
    }
  }
  throw new Error("Invalid media text");
}

export type { MediaTextDetail, MediaTextHead };
export { mediaTextKey, parseMediaHead, readMediaText };
