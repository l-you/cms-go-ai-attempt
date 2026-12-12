import type {
  AddTagLocaleMutationVariables,
  EditTagIdentifierMutationVariables,
  EditTagTitleMutationVariables,
  Locale,
  RestoreTagSharedMutationVariables,
  RestoreTagTranslationMutationVariables,
  RetireTagMutationVariables,
  TagWriteInputField,
  TagWriteOutcomeFragment,
  TagWriteRejectionCode,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";
import { parseHead } from "./tag-detail.ts";

const outcome = /* GraphQL */ `
  fragment TagWriteOutcome on TagWriteResult {
    __typename
    ... on TagWriteAccepted { tagId locale retired head { revisionId version } }
    ... on TagWriteStale { current { revisionId version } retired }
    ... on TagWriteRejected { code }
    ... on TagWriteInvalidInput { field }
    ... on CommandConflict { conflictCode: code }
  }
`;
const identifier = /* GraphQL */ `
  mutation EditTagIdentifier($input: EditTagIdentifierInput!) {
    editTagIdentifier(input: $input) { ...TagWriteOutcome }
  }
`;
const title = /* GraphQL */ `
  mutation EditTagTitle($input: EditTagTitleInput!) {
    editTagTitle(input: $input) { ...TagWriteOutcome }
  }
`;
const add = /* GraphQL */ `
  mutation AddTagLocale($input: AddTagLocaleInput!) {
    addTagLocale(input: $input) { ...TagWriteOutcome }
  }
`;
const shared = /* GraphQL */ `
  mutation RestoreTagShared($input: RestoreTagSharedInput!) {
    restoreTagShared(input: $input) { ...TagWriteOutcome }
  }
`;
const translation = /* GraphQL */ `
  mutation RestoreTagTranslation($input: RestoreTagTranslationInput!) {
    restoreTagTranslation(input: $input) { ...TagWriteOutcome }
  }
`;
const retire = /* GraphQL */ `
  mutation RetireTag($input: RetireTagInput!) {
    retireTag(input: $input) { ...TagWriteOutcome }
  }
`;

type TagWriteCommand =
  | { kind: "identifier"; input: EditTagIdentifierMutationVariables["input"] }
  | { kind: "title"; input: EditTagTitleMutationVariables["input"] }
  | { kind: "add"; input: AddTagLocaleMutationVariables["input"] }
  | { kind: "restoreShared"; input: RestoreTagSharedMutationVariables["input"] }
  | { kind: "restoreTranslation"; input: RestoreTagTranslationMutationVariables["input"] }
  | { kind: "retire"; input: RetireTagMutationVariables["input"] };
type TagWriteResult = TagWriteOutcomeFragment | Readonly<{ __typename: "Unavailable" }>;
const unauthorizedStatus = 401;
const unavailable = { __typename: "Unavailable" } as const;
const invalidInput = `TagWrite${"InvalidInput"}` as const;
const rejectionCodes = [
  "UNAUTHENTICATED",
  "FORBIDDEN",
  "SCOPE_NOT_FOUND",
  "SOURCE_NOT_FOUND",
  "TAG_RETIRED",
  "IDENTIFIER_TAKEN",
] as const satisfies readonly TagWriteRejectionCode[];
const fields = [
  "COMMAND_ID",
  "TAG_ID",
  "LOCALE",
  "EXPECTED_REVISION_ID",
  "EXPECTED_VERSION",
  "SOURCE_REVISION_ID",
  "IDENTIFIER",
  "TITLE",
] as const satisfies readonly TagWriteInputField[];
const operations = {
  identifier: { query: identifier, field: "editTagIdentifier" },
  title: { query: title, field: "editTagTitle" },
  add: { query: add, field: "addTagLocale" },
  restoreShared: { query: shared, field: "restoreTagShared" },
  restoreTranslation: { query: translation, field: "restoreTagTranslation" },
  retire: { query: retire, field: "retireTag" },
} as const;

function parseResult(value: unknown, command: TagWriteCommand): TagWriteResult {
  if (!isObject(value)) {
    return unavailable;
  }
  let expected: Readonly<{ tagId: string; locale?: Locale | null }>;
  if (command.kind === "add") {
    expected = command.input;
  } else {
    expected = command.input.target;
  }
  const expectedLocale = expected.locale ?? null;
  const { __typename, tagId, locale, retired, head, current } = value;
  if (
    __typename === "TagWriteAccepted" &&
    tagId === expected.tagId &&
    locale === expectedLocale &&
    typeof retired === "boolean"
  ) {
    return { __typename, tagId, locale: expectedLocale, retired, head: parseHead(head) };
  }
  if (__typename === "TagWriteStale" && typeof retired === "boolean") {
    return { __typename, current: parseHead(current), retired };
  }
  return parseRejection(value);
}

function parseRejection(value: Record<string, unknown>): TagWriteResult {
  const { __typename, code, field, conflictCode } = value;
  if (__typename === "TagWriteRejected") {
    const known = rejectionCodes.find((candidate) => candidate === code);
    if (known !== undefined) {
      return { __typename, code: known };
    }
  }
  if (__typename === invalidInput) {
    const known = fields.find((candidate) => candidate === field);
    if (known !== undefined) {
      return { __typename, field: known };
    }
  }
  if (__typename === "CommandConflict" && conflictCode === "COMMAND_CONFLICT") {
    return { __typename, conflictCode };
  }
  return unavailable;
}

async function writeTag(
  command: TagWriteCommand,
  request: typeof fetch = fetch,
): Promise<TagWriteResult> {
  const { query, field } = operations[command.kind];
  const options = requestOptions(undefined);
  options.headers.set("Content-Type", "application/json");
  try {
    const response = await request("/graphql", {
      ...options,
      method: "POST",
      body: JSON.stringify({ query: `${query}\n${outcome}`, variables: { input: command.input } }),
    });
    if (response.status === unauthorizedStatus) {
      return { __typename: "TagWriteRejected", code: "UNAUTHENTICATED" };
    }
    const mime = jsonMediaType(response);
    if (
      response.ok &&
      (mime === "application/json" || mime === "application/graphql-response+json")
    ) {
      const payload: unknown = await response.json();
      if (isObject(payload)) {
        const { data, errors } = payload;
        if (errors === undefined && isObject(data)) {
          return parseResult(data[field], command);
        }
      }
    }
  } catch {
    return unavailable;
  }
  return unavailable;
}

export type { TagWriteCommand, TagWriteResult };
export { writeTag };
