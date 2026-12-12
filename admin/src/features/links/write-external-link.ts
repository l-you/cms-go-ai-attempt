import type {
  AddLinkLocaleMutationVariables,
  EditLinkTargetMutationVariables,
  EditLinkTitleMutation,
  EditLinkTitleMutationVariables,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";
import { parseHead } from "./external-link-detail.ts";

const operation = /* GraphQL */ `
  mutation EditLinkTitle($input: EditExternalLinkTitleInput!) {
    editExternalLinkTitle(input: $input) {
      __typename
      ... on ExternalLinkWritten { linkId locale head { revisionId version } }
      ... on ExternalLinkWriteStale { current { revisionId version } }
      ... on ExternalLinkWriteRejected { code }
      ... on ExternalLinkWriteInvalidInput { field }
      ... on CommandConflict { conflictCode: code }
    }
  }
`;

const targetOperation = /* GraphQL */ `
  mutation EditLinkTarget($input: EditExternalLinkTargetInput!) {
    editExternalLinkTarget(input: $input) {
      __typename
      ... on ExternalLinkWritten { linkId locale head { revisionId version } }
      ... on ExternalLinkWriteStale { current { revisionId version } }
    }
  }
`;

const addOperation = /* GraphQL */ `
  mutation AddLinkLocale($input: AddExternalLinkLocaleInput!) {
    addExternalLinkLocale(input: $input) {
      __typename
      ... on ExternalLinkWritten { linkId locale head { revisionId version } }
      ... on ExternalLinkWriteStale { current { revisionId version } }
    }
  }
`;

type TitleInput = EditLinkTitleMutationVariables["input"];
type LinkWriteCommand =
  | { kind: "title"; input: TitleInput }
  | { kind: "target"; input: EditLinkTargetMutationVariables["input"] }
  | { kind: "add"; input: AddLinkLocaleMutationVariables["input"] };

function writeOperation(kind: LinkWriteCommand["kind"]) {
  switch (kind) {
    case "target":
      return { query: targetOperation, field: "editExternalLinkTarget" };
    case "add":
      return { query: addOperation, field: "addExternalLinkLocale" };
    default:
      return { query: operation, field: "editExternalLinkTitle" };
  }
}

type Receipt = Extract<
  EditLinkTitleMutation["editExternalLinkTitle"],
  { __typename: "ExternalLinkWritten" }
>;
type LinkWriteResult =
  | { kind: "saved"; head: Receipt["head"] }
  | { kind: "stale"; head: Receipt["head"] }
  | { kind: "rejected" | "unavailable" };

const unavailable = { kind: "unavailable" } as const;
const invalidInputType = `ExternalLinkWrite${"InvalidInput"}`;

function parseResult(value: unknown, command: LinkWriteCommand): LinkWriteResult {
  if (!isObject(value)) {
    return unavailable;
  }
  let expected: { linkId: string; locale?: string | null | undefined };
  if (command.kind === "add") {
    expected = command.input;
  } else {
    expected = command.input.target;
  }
  const { __typename: type, linkId, locale, head, current } = value;
  if (
    type === "ExternalLinkWritten" &&
    linkId === expected.linkId &&
    locale === (expected.locale ?? null)
  ) {
    return { kind: "saved", head: parseHead(head) };
  }
  if (type === "ExternalLinkWriteStale") {
    return { kind: "stale", head: parseHead(current) };
  }
  if (
    type === "ExternalLinkWriteRejected" ||
    type === invalidInputType ||
    type === "CommandConflict"
  ) {
    return { kind: "rejected" };
  }
  return unavailable;
}

async function writeExternalLink(command: LinkWriteCommand): Promise<LinkWriteResult> {
  const { query, field } = writeOperation(command.kind);
  const variables = { input: command.input };
  const options = requestOptions(undefined);
  options.headers.set("Content-Type", "application/json");
  try {
    const response = await fetch("/graphql", {
      ...options,
      method: "POST",
      body: JSON.stringify({ query, variables }),
    });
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

export type { LinkWriteCommand, LinkWriteResult };
export { writeExternalLink };
