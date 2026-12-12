import { isObject } from "../../admin/src/features/auth/browser-wire.ts";

type Page = import("playwright").Page;
type FixtureHead = Readonly<{ revisionId: string; version: string }>;

async function readFixtureMediaText(page: Page, origin: URL, mediaId: string) {
  const response = await page.request.post(new URL("/graphql", origin).href, {
    headers: { origin: origin.origin },
    data: {
      query: `query BrowserMediaHead($scope: MediaTextScope!) {
        adminMediaText(scope: $scope) { head { revisionId version } alt description caption }
      }`,
      variables: { scope: { id: mediaId, locale: "UK_UA" } },
    },
  });
  const value: unknown = await response.json();
  if (isObject(value)) {
    const { data } = value;
    if (isObject(data)) {
      const { adminMediaText: text } = data;
      if (isObject(text) && isObject(text["head"])) {
        const { revisionId, version } = text["head"];
        if (typeof revisionId === "string" && typeof version === "string") {
          return { head: { revisionId, version }, text };
        }
      }
    }
  }
  throw new Error("Missing media text fixture head");
}

async function writeFixtureMediaText(
  page: Page,
  origin: URL,
  mediaId: string,
  edit: Readonly<{ head: FixtureHead; alt: string }>,
) {
  const { head, alt } = edit;
  const response = await page.request.post(new URL("/graphql", origin).href, {
    headers: { origin: origin.origin },
    data: {
      query: `mutation BrowserForeignMediaEdit($input: EditMediaTranslationInput!) {
        editMediaTranslation(input: $input) { __typename }
      }`,
      variables: {
        input: {
          commandId: crypto.randomUUID(),
          target: {
            scope: { id: mediaId, locale: "UK_UA" },
            expectedRevisionId: head.revisionId,
            expectedVersion: head.version,
          },
          text: { alt, description: null, caption: null },
        },
      },
    },
  });
  if (!(await response.text()).includes('"__typename":"MediaTranslationAccepted"')) {
    throw new Error("Concurrent media fixture edit failed");
  }
}

export { readFixtureMediaText, writeFixtureMediaText };
