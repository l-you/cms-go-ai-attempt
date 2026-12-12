import type {
  CreateExternalLinkInput,
  CreateExternalLinkMutation,
  CreateExternalLinkMutationVariables,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  mutation CreateExternalLink($input: CreateExternalLinkInput!) {
    createExternalLink(input: $input) {
      __typename
      ... on ExternalLinkCreated {
        externalLinkId
        globalRevisionId
        localeRevisionId
      }
      ... on ExternalLinkCreationInvalidInput {
        field
      }
      ... on ExternalLinkCreationRejected {
        code
      }
      ... on CommandConflict {
        conflictCode: code
      }
    }
  }
`;

type CreationResult = CreateExternalLinkMutation["createExternalLink"];
type LinkCreationResult = CreationResult | Readonly<{ __typename: "Unavailable" }>;

const invalidInputType = `ExternalLinkCreation${"InvalidInput"}` as const;
const unavailable = { __typename: "Unavailable" } as const;
const unauthenticated = {
  __typename: "ExternalLinkCreationRejected",
  code: "UNAUTHENTICATED",
} as const;
const unauthorizedStatus = 401;
const revisionId = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u;

function isRevisionId(value: unknown): value is string {
  return typeof value === "string" && revisionId.test(value);
}

function readCreationResult(value: Record<string, unknown>): LinkCreationResult {
  const { __typename, externalLinkId, globalRevisionId, localeRevisionId } = value;
  switch (__typename) {
    case "ExternalLinkCreated":
      if (
        isRevisionId(externalLinkId) &&
        isRevisionId(globalRevisionId) &&
        isRevisionId(localeRevisionId)
      ) {
        return { __typename, externalLinkId, globalRevisionId, localeRevisionId };
      }
      break;
    case invalidInputType: {
      const { field } = value;
      if (
        field === "COMMAND_ID" ||
        field === "TARGET_URL" ||
        field === "LOCALE" ||
        field === "TITLE"
      ) {
        return { __typename, field };
      }
      break;
    }
    case "ExternalLinkCreationRejected": {
      const { code } = value;
      if (code === "UNAUTHENTICATED" || code === "FORBIDDEN" || code === "TARGET_URL_TAKEN") {
        return { __typename, code };
      }
      break;
    }
    case "CommandConflict": {
      const { conflictCode } = value;
      if (conflictCode === "COMMAND_CONFLICT") {
        return { __typename, conflictCode };
      }
      break;
    }
    default:
      break;
  }
  return unavailable;
}

function readPayload(payload: unknown): LinkCreationResult {
  if (!isObject(payload)) {
    return unavailable;
  }

  const { data, errors } = payload;
  if (errors !== undefined) {
    if (Array.isArray(errors) && errors.length > 0 && errors.every(isUnauthenticated)) {
      return unauthenticated;
    }
    return unavailable;
  }
  if (isObject(data)) {
    const { createExternalLink: result } = data;
    if (isObject(result)) {
      return readCreationResult(result);
    }
  }
  return unavailable;
}

function isUnauthenticated(error: unknown): boolean {
  if (!isObject(error)) {
    return false;
  }
  const { extensions } = error;
  if (!isObject(extensions)) {
    return false;
  }
  const { code } = extensions;
  return code === "UNAUTHENTICATED";
}

async function createExternalLink(
  input: CreateExternalLinkInput,
  request: typeof fetch = fetch,
  signal?: AbortSignal,
): Promise<LinkCreationResult> {
  const variables: CreateExternalLinkMutationVariables = { input };
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");
  try {
    const reply = await request("/graphql", {
      ...options,
      method: "POST",
      body: JSON.stringify({ query: operation, variables }),
    });
    if (reply.status === unauthorizedStatus) {
      return unauthenticated;
    }
    const mime = jsonMediaType(reply);
    if (reply.ok && (mime === "application/json" || mime === "application/graphql-response+json")) {
      const payload: unknown = await reply.json();
      return readPayload(payload);
    }
  } catch {
    return unavailable;
  }
  return unavailable;
}

export type { LinkCreationResult };
export { createExternalLink };
