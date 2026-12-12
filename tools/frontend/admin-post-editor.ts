import { createBrowserAuthor } from "./admin-author-creation.ts";
import { verifyPostDeletion } from "./admin-post-deletion.ts";
import { verifyPostHistory } from "./admin-post-history.ts";
import { verifyPostMedia } from "./admin-post-media.ts";
import { verifyPostPagination } from "./admin-post-pagination.ts";
import { verifyPostPublication } from "./admin-post-publication.ts";
import { verifyPostUnpublication } from "./admin-post-unpublication.ts";
import { verifyPostWideUnpublication } from "./admin-post-wide-unpublication.ts";
import { verifySharedDraft } from "./admin-shared-draft.ts";

type Page = import("playwright").Page;
const postReceiptId = /"postId":"([0-9a-f-]+)"/u;

async function verifyPostEditor(page: Page): Promise<void> {
  const authorId = await createBrowserAuthor(page);

  const post = page.getByRole("region", { name: "New post" });
  await post.getByLabel("Author ID").fill(authorId);
  await post.getByLabel("Post slug").fill("browser-lexical-post");
  await post.getByLabel("Markdown", { exact: true }).fill("**Browser draft**");
  await post.getByRole("button", { name: "Use rich text" }).click();
  const rich = post.getByTitle("Post body");
  await rich.getByText("Browser draft", { exact: true }).waitFor();
  await rich.click();
  await rich.press("End");
  await page.keyboard.insertText(" revised");
  await post.getByRole("button", { name: "Use Markdown" }).click();
  const markdown = await post.locator("textarea").inputValue();
  if (!(markdown.includes("Browser draft") && markdown.includes("revised"))) {
    throw new Error("Lexical changes did not reach Markdown");
  }

  const createdPost = page.waitForResponse(
    (response) => response.request().postData()?.includes("mutation CreatePost") === true,
  );
  await post.getByRole("button", { name: "Create draft" }).click();
  await post.getByText("Post draft created.", { exact: true }).waitFor();
  const receipt = await (await createdPost).text();
  const postId = postReceiptId.exec(receipt)?.[1];
  if (postId === undefined) {
    throw new Error("Post creation receipt has no post ID");
  }
  await page
    .getByRole("region", { name: "Posts", exact: true })
    .getByRole("button", { name: "browser-lexical-post", exact: true })
    .waitFor();
  await verifyPostPagination(page, authorId);
  await verifyAutosaveConflict(page, postId);
}

async function openPostDraft(page: Page, postId: string) {
  const editor = page.getByRole("region", { name: "Edit post draft" });
  await editor.getByLabel("Post ID").fill(postId);
  await editor.getByLabel("Draft language").selectOption("DE_DE");
  await editor.getByRole("button", { name: "Open draft" }).click();
  await editor.getByText("Draft loaded.", { exact: true }).waitFor();
  return editor;
}

async function verifyAutosaveConflict(page: Page, postId: string): Promise<void> {
  const posts = page.getByRole("region", { name: "Posts", exact: true });
  await posts.getByLabel("Search posts").fill("Browser draft");
  await posts.getByRole("button", { name: "Apply post filters" }).click();
  await page.waitForURL((url) => url.searchParams.get("postsSearch") === "Browser draft");
  await page.reload();
  if ((await posts.getByLabel("Search posts").inputValue()) !== "Browser draft") {
    throw new Error("Post filters must be restored from the URL");
  }
  const row = posts.getByRole("row").filter({ hasText: "browser-lexical-post" });
  await row.getByRole("button", { name: "browser-lexical-post" }).click();
  const editor = page.getByRole("region", { name: "Edit post draft" });
  await editor.getByText("Draft loaded.", { exact: true }).waitFor();
  const other = await page.context().newPage();
  try {
    await other.goto(page.url());
    const competing = await openPostDraft(other, postId);
    await verifySharedDraft(page, other);
    await competing.getByLabel("Draft title").fill("Server title");
    await competing.getByRole("textbox", { name: "Markdown", exact: true }).fill("Server draft");
    await competing.getByText("Draft saved.", { exact: true }).waitFor();

    const local = editor.getByRole("textbox", { name: "Markdown", exact: true });
    await editor.getByLabel("Draft title").fill("Local title");
    await editor.getByLabel("Draft slug").fill("local-revision");
    await editor.getByLabel("SEO title", { exact: true }).fill("Local SEO");
    await local.fill("Local draft");
    await editor.getByText("The draft changed elsewhere. Autosave paused.").waitFor();
    await editor.getByRole("button", { name: "Compare current draft" }).click();
    await editor.getByText("Server draft", { exact: true }).waitFor();
    if ((await local.inputValue()) !== "Local draft") {
      throw new Error("A stale revision must preserve the local draft");
    }
    await editor.getByRole("button", { name: "Save my draft as a new revision" }).click();
    await editor.getByText("Draft saved.", { exact: true }).waitFor();
    await other.reload();
    const reopened = await openPostDraft(other, postId);
    if (
      (await reopened.getByLabel("Draft title").inputValue()) !== "Local title" ||
      (await reopened.getByLabel("Draft slug").inputValue()) !== "local-revision" ||
      (await reopened.getByLabel("SEO title", { exact: true }).inputValue()) !== "Local SEO"
    ) {
      throw new Error("The confirmed revision must persist localized fields");
    }
    await verifyPostMedia(other, postId);
    await verifyPostPublication(other, reopened);
    await verifyPostHistory(other, reopened);
    await verifyPostUnpublication(other, reopened);
    await verifyPostWideUnpublication(other, reopened);
    await verifyPostDeletion(other, reopened);
  } finally {
    await other.close();
  }
}

export { verifyPostEditor };
