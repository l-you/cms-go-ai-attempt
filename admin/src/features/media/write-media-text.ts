import type {
  AddMediaLocaleInput,
  EditMediaTranslationInput,
  MediaTextScope,
  RestoreMediaTranslationInput,
} from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { mediaGraph } from "./media-graph.ts";
import { type MediaTextHead, parseMediaHead } from "./media-text.ts";

const edit = /* GraphQL */ `
  mutation EditAdminMediaText($input: EditMediaTranslationInput!) {
    editMediaTranslation(input: $input) {
      __typename
      ... on MediaTranslationAccepted { mediaId locale head { revisionId version } unchanged }
      ... on MediaTranslationRejected { code }
      ... on MediaTranslationInvalid { invalidCode: code }
      ... on CommandConflict { conflictCode: code }
    }
  }
`;
const add = /* GraphQL */ `
  mutation AddAdminMediaLocale($input: AddMediaLocaleInput!) {
    addMediaLocale(input: $input) {
      __typename
      ... on MediaTranslationAccepted { mediaId locale head { revisionId version } unchanged }
      ... on MediaTranslationRejected { code }
      ... on MediaTranslationInvalid { invalidCode: code }
      ... on CommandConflict { conflictCode: code }
    }
  }
`;

const restore = /* GraphQL */ `
  mutation RestoreAdminMediaText($input: RestoreMediaTranslationInput!) {
    restoreMediaTranslation(input: $input) {
      __typename
      ... on MediaTranslationAccepted { mediaId locale head { revisionId version } unchanged }
      ... on MediaTranslationRejected { code }
      ... on MediaTranslationInvalid { invalidCode: code }
      ... on CommandConflict { conflictCode: code }
    }
  }
`;

type MediaTextCommand =
  | Readonly<{ kind: "restore"; input: RestoreMediaTranslationInput }>
  | Readonly<{ kind: "edit"; input: EditMediaTranslationInput }>
  | Readonly<{ kind: "add"; input: AddMediaLocaleInput }>;
type MediaTextResult =
  | Readonly<{ kind: "saved"; head: MediaTextHead }>
  | Readonly<{ kind: "stale" | "rejected" | "unknown" }>;

function parseTextResult(value: unknown, scope: MediaTextScope): MediaTextResult {
  if (isObject(value)) {
    const { __typename, mediaId, locale, head, unchanged, code } = value;
    if (
      __typename === "MediaTranslationAccepted" &&
      mediaId === scope.id &&
      locale === scope.locale &&
      typeof unchanged === "boolean"
    ) {
      return { kind: "saved", head: parseMediaHead(head) };
    }
    if (__typename === "MediaTranslationRejected" && code === "STALE_REVISION") {
      return { kind: "stale" };
    }
    if (
      __typename === "MediaTranslationRejected" ||
      __typename === "MediaTranslationInvalid" ||
      __typename === "CommandConflict"
    ) {
      return { kind: "rejected" };
    }
  }
  return { kind: "unknown" };
}

async function writeMediaText(
  command: MediaTextCommand,
  signal: AbortSignal,
): Promise<MediaTextResult> {
  try {
    if (command.kind === "add") {
      const { addMediaLocale } = await mediaGraph(add, { input: command.input }, signal);
      return parseTextResult(addMediaLocale, command.input.scope);
    }
    if (command.kind === "restore") {
      const { restoreMediaTranslation } = await mediaGraph(
        restore,
        { input: command.input },
        signal,
      );
      return parseTextResult(restoreMediaTranslation, command.input.target.scope);
    }
    const { editMediaTranslation } = await mediaGraph(edit, { input: command.input }, signal);
    return parseTextResult(editMediaTranslation, command.input.target.scope);
  } catch {
    return { kind: "unknown" };
  }
}

export type { MediaTextCommand, MediaTextResult };
export { writeMediaText };
