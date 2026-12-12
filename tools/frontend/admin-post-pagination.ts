type Page = import("playwright").Page;

const extraPosts = 20;
const marker = "Pagination fixture";

async function verifyPostPagination(page: Page, authorId: string): Promise<void> {
  await seedPostPage(page, authorId);
  const posts = page.getByRole("region", { name: "Posts", exact: true });
  const search = posts.getByLabel("Search posts");
  await search.fill(marker);
  await posts.getByRole("button", { name: "Apply post filters" }).click();
  const next = posts.getByRole("button", { name: "Next post page" });
  await next.click();
  await page.waitForURL((url) => url.searchParams.has("postsAfter"));
  const oldest = posts.getByRole("button", { name: "Pagination fixture oldest", exact: true });
  await oldest.waitFor();
  await page.goBack();
  await next.waitFor();
  await oldest.waitFor({ state: "hidden" });
  await next.click();
  await oldest.waitFor();
  const author = posts.getByRole("group", { name: "Post author filter" });
  await author.getByRole("button", { name: "Browse authors" }).click();
  await author.getByLabel("Choose author").selectOption(authorId);
  await author.getByRole("button", { name: "Use as filter" }).click();
  await posts.getByRole("button", { name: "Apply post filters" }).click();
  await page.waitForURL(
    (url) =>
      url.searchParams.get("postsAuthor") === authorId && !url.searchParams.has("postsAfter"),
  );
  await next.waitFor();
  await search.fill("Browser draft");
  await posts.getByRole("button", { name: "Apply post filters" }).click();
  await page.waitForURL(
    (url) =>
      url.searchParams.get("postsSearch") === "Browser draft" &&
      !url.searchParams.has("postsAfter"),
  );
  await posts.getByRole("button", { name: "browser-lexical-post", exact: true }).waitFor();
}

async function seedPostPage(page: Page, authorId: string): Promise<void> {
  await page.evaluate(
    async ({ author, count, title }) => {
      const query = `mutation PaginationPost($input: CreatePostInput!) {
      createPost(input: $input) { __typename }
    }`;

      for (let index = 0; index <= count; index++) {
        const suffix = index === 0 ? "oldest" : String(index);
        const input = {
          commandId: crypto.randomUUID(),
          locale: "DE_DE",
          title: `${title} ${suffix}`,
          markdown: "Pagination test draft",
          slug: `pagination-fixture-${suffix}`,
          authorIds: [author],
          tagIds: [],
        };
        const response = await fetch("/graphql", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ query, variables: { input } }),
        });
        const result = await response.text();
        if (!(response.ok && result.includes('"__typename":"PostCreated"'))) {
          throw new Error(`Pagination fixture creation failed for row ${suffix}`);
        }
      }
    },
    { author: authorId, count: extraPosts, title: marker },
  );
}

export { verifyPostPagination };
