import { verifyMediaPreview } from "./admin-media-preview.ts";

type Page = import("playwright").Page;
const animation =
  "R0lGODlhAwACAIAAAAAAAP///yH/C05FVFNDQVBFMi4wAwEAAAAh+QQAAgAAACwAAAAA" +
  "AwACAAACAoRfACH5BAACAAAALAAAAAADAAIAAAICjF8AOw==";
const mediaIdentity = /"mediaId":"([0-9a-f-]+)"/u;

async function verifyGIFUpload(page: Page, origin: URL): Promise<void> {
  const form = page.getByRole("region", { name: "Upload media", exact: true });
  await form.getByRole("button", { name: "New upload", exact: true }).click();
  const file = form.getByLabel("Image file");
  if ((await file.getAttribute("accept"))?.split(",").includes("image/gif") !== true) {
    throw new Error("The upload picker must expose verified GIF support");
  }
  await form.getByLabel("Upload language").selectOption("UK_UA");
  await file.setInputFiles({
    name: "browser-animation.gif",
    mimeType: "image/gif",
    buffer: Buffer.from(animation, "base64"),
  });
  await form.getByLabel("Alternative text", { exact: true }).fill("Animated GIF fixture");
  await form.getByRole("button", { name: "Upload image", exact: true }).click();
  await form.getByText("Media is ready.", { exact: true }).waitFor();
  const upload = new URL(page.url()).searchParams.get("upload");
  const status = await page.request.post(new URL("/graphql", origin).href, {
    data: {
      query: "query ($id:UUID!){mediaUploadStatus(uploadId:$id){mediaId}}",
      variables: { id: upload },
    },
  });
  const mediaId = mediaIdentity.exec(await status.text())?.[1];
  if (mediaId === undefined) {
    throw new Error("GIF verification must register a live file");
  }
  const metadata = await page.request.post(new URL("/graphql", origin).href, {
    data: {
      query: "query($id:UUID!){publicMedia(input:{id:$id,locale:UK_UA}){contentType width height}}",
      variables: { id: mediaId },
    },
  });
  const body = await metadata.text();
  if (
    !(
      body.includes('"contentType":"image/gif"') &&
      body.includes('"width":3') &&
      body.includes('"height":2')
    )
  ) {
    throw new Error("The worker must retain the GIF MIME and logical canvas");
  }
  await page.getByRole("button", { name: "Edit browser-animation.gif", exact: true }).click();
  const editor = page.getByRole("region", { name: "Media metadata", exact: true });
  await verifyMediaPreview(page, editor);
  await editor.getByRole("button", { name: "Close media editor", exact: true }).click();
}

export { verifyGIFUpload };
