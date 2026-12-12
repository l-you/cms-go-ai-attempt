import { verifyAccessibility, verifyAdminTheme } from "./admin-appearance.ts";
import { verifyMediaPreview } from "./admin-media-preview.ts";

type Page = import("playwright").Page;
type Locator = import("playwright").Locator;

async function selectMedia(region: Locator) {
  await region.getByRole("button", { name: "Browse media", exact: true }).click();
  await region.getByRole("button", { name: "Next media choices" }).click();
  await region.getByLabel("Choose media", { exact: true }).selectOption({
    label: "browser-picker.png — No translation",
  });
  await region.getByRole("button", { name: "Use media", exact: true }).click();
  await region.getByText("browser-picker.png", { exact: true }).waitFor();
}

async function verifyPostMedia(page: Page, postId: string): Promise<void> {
  const editor = page.getByRole("region", { name: "Edit post draft" });
  const attachment = editor.getByRole("region", { name: "Post attachment", exact: true });
  const seo = editor.getByRole("region", { name: "SEO image", exact: true });
  await selectMedia(attachment);
  const shared = editor.getByRole("form", { name: "Shared draft" });
  await shared.getByRole("button", { name: "Save shared draft" }).click();
  await shared.getByText("Shared draft saved.", { exact: true }).waitFor();
  await selectMedia(seo);
  await editor.getByText("Draft saved.", { exact: true }).waitFor();
  const cleared = page.waitForResponse(
    (reply) => reply.request().postData()?.includes("mutation SavePostDraft") === true,
  );
  await seo.getByRole("button", { name: "Clear media", exact: true }).click();
  await editor.getByText("Draft saved.", { exact: true }).waitFor();
  await seo.getByText("No media selected.", { exact: true }).waitFor();
  if ((await cleared).request().postData()?.includes('"seoMediaId":null') !== true) {
    throw new Error("Clearing SEO media must persist a null reference");
  }
  await selectMedia(seo);
  await editor.getByText("Draft saved.", { exact: true }).waitFor();
  await page.reload();
  await editor.getByLabel("Post ID").fill(postId);
  await editor.getByLabel("Draft language").selectOption("DE_DE");
  await editor.getByRole("button", { name: "Open draft" }).click();
  await editor.getByText("Draft loaded.", { exact: true }).waitFor();
  await attachment.getByText("browser-picker.png", { exact: true }).waitFor();
  await seo.getByText("browser-picker.png", { exact: true }).waitFor();
  await seo.getByText("No translation", { exact: true }).waitFor();
  await verifyMediaPreview(page, seo);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark" });
  await seo.getByRole("button", { name: "Browse media", exact: true }).click();
  await seo.getByLabel("Choose media", { exact: true }).waitFor();
  await verifyAdminTheme(page, "dark");
  await verifyAccessibility(page);
  await seo.screenshot({ path: "/tmp/cms-go-media-preview.png" });
  await seo.getByRole("button", { name: "Cancel media selection" }).click();
  await page.setViewportSize({ width: 1280, height: 900 });
  if ((await attachment.getByRole("textbox").count()) !== 0) {
    throw new Error("Media references must not require manual IDs");
  }
}

export { verifyPostMedia };
