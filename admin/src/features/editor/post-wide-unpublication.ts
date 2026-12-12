import type {
  AdminWholePostPublicationQuery,
  AdminWholePostPublicationQueryVariables,
  WithdrawAllPostLocalesMutationVariables,
} from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { isLocale } from "../links/locale-registry.ts";
import { draftGraph } from "./post-draft.ts";
import { uuidV7 } from "./post-list-url.ts";
import type { UnpublicationResult } from "./post-unpublication.ts";

const read = /* GraphQL */ `
  query AdminWholePostPublication($selector: AdminPostPublicationSelector!) {
    adminPostPublication(selector: $selector) {
      postId sharedRevisionId locales { locale localeRevisionId enabled }
    }
  }
`;

const withdraw = /* GraphQL */ `
  mutation WithdrawAllPostLocales($input: UnpublishAllPostLocalesInput!) {
    unpublishAllPostLocales(input: $input) {
      __typename
      ... on PostWideUnpublished {
        postId sharedRevisionId firstPublishedAt locales { locale localeRevisionId }
      }
      ... on PostUnpublishRejected { code }
    }
  }
`;

type WidePublication = NonNullable<AdminWholePostPublicationQuery["adminPostPublication"]>;
type WideUnpublishCommand = WithdrawAllPostLocalesMutationVariables["input"];

const maximumLocales = 8;

function readWidePublication(value: unknown, postId: string): WidePublication | null {
  if (value === null) {
    return null;
  }
  if (!isObject(value) || value["postId"] !== postId) {
    throw new Error("Invalid post publication target");
  }
  const { sharedRevisionId, locales } = value;
  if (typeof sharedRevisionId !== "string" || !uuidV7.test(sharedRevisionId)) {
    throw new Error("Invalid shared publication");
  }
  if (!Array.isArray(locales) || locales.length === 0 || locales.length > maximumLocales) {
    throw new Error("Invalid localized publication set");
  }
  return { postId, sharedRevisionId, locales: readPublishedLocales(locales) };
}

function readPublishedLocales(values: readonly unknown[]): WidePublication["locales"] {
  const locales: WidePublication["locales"][number][] = [];
  const seen = new Set<string>();
  for (const value of values) {
    if (!isObject(value)) {
      throw new Error("Invalid published locale");
    }
    const { locale, localeRevisionId, enabled } = value;
    if (
      !isLocale(locale) ||
      seen.has(locale) ||
      typeof localeRevisionId !== "string" ||
      !uuidV7.test(localeRevisionId) ||
      typeof enabled !== "boolean"
    ) {
      throw new Error("Invalid published locale");
    }
    seen.add(locale);
    locales.push({ locale, localeRevisionId, enabled });
  }
  return locales;
}

function wideUnpublicationInput(
  snapshot: WidePublication,
  commandId: string,
): WideUnpublishCommand {
  return {
    commandId,
    postId: snapshot.postId,
    expectedSharedRevisionId: snapshot.sharedRevisionId,
    expectedLocales: snapshot.locales.map(({ locale, localeRevisionId }) => ({
      locale,
      localeRevisionId,
    })),
  };
}

function exactLocaleReceipt(expected: WideUnpublishCommand["expectedLocales"], value: unknown) {
  if (!Array.isArray(value) || value.length !== expected.length) {
    return false;
  }
  const rows: readonly unknown[] = value;
  return expected.every(({ locale, localeRevisionId }) =>
    rows.some(
      (row) =>
        isObject(row) && row["locale"] === locale && row["localeRevisionId"] === localeRevisionId,
    ),
  );
}

function readWideWithdrawal(value: unknown, input: WideUnpublishCommand): UnpublicationResult {
  if (!isObject(value)) {
    return "unavailable";
  }
  const { __typename, code, postId, sharedRevisionId, firstPublishedAt, locales } = value;
  if (__typename === "CommandConflict") {
    return "stale";
  }
  if (__typename === "PostUnpublishRejected") {
    return code === "STALE_REVISION" ? "stale" : "rejected";
  }
  if (
    __typename === "PostWideUnpublished" &&
    postId === input.postId &&
    sharedRevisionId === input.expectedSharedRevisionId &&
    typeof firstPublishedAt === "string" &&
    Number.isFinite(Date.parse(firstPublishedAt)) &&
    exactLocaleReceipt(input.expectedLocales, locales)
  ) {
    return "unpublished";
  }
  return "unavailable";
}

async function loadWidePublication(postId: string): Promise<WidePublication | null> {
  const variables: AdminWholePostPublicationQueryVariables = { selector: { postId } };
  const { adminPostPublication } = await draftGraph(read, variables);
  return readWidePublication(adminPostPublication, postId);
}

async function unpublishWholePost(input: WideUnpublishCommand): Promise<UnpublicationResult> {
  try {
    const variables: WithdrawAllPostLocalesMutationVariables = { input };
    const { unpublishAllPostLocales } = await draftGraph(withdraw, variables);
    return readWideWithdrawal(unpublishAllPostLocales, input);
  } catch {
    return "unavailable";
  }
}

export type { WidePublication, WideUnpublishCommand };
export {
  loadWidePublication,
  readWidePublication,
  readWideWithdrawal,
  unpublishWholePost,
  wideUnpublicationInput,
};
