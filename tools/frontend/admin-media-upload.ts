import { verifyMediaDeletion } from "./admin-media-deletion.ts";
import { verifyGIFUpload } from "./admin-media-gif.ts";
import { verifyMediaText } from "./admin-media-text.ts";

type Page = import("playwright").Page;

async function verifyMediaUpload(page: Page, origin: URL): Promise<void> {
  await page.getByRole("link", { name: "Media library", exact: true }).click();
  await page.waitForURL(new URL("/admin/media/", origin).href);
  await prepareBrowserUpload(page);
  await retryCommittedFinalization(page, origin);
  await page.reload();
  await page
    .getByRole("region", { name: "Upload media", exact: true })
    .getByText("Media is ready.", { exact: true })
    .waitFor();
  const upload = new URL(page.url()).searchParams.get("upload");
  if (upload === null) {
    throw new Error("Upload progress must survive reload through an opaque upload ID");
  }
  const result = await page.request.post(new URL("/graphql", origin).href, {
    headers: { origin: origin.origin },
    data: {
      query: `query BrowserCompletedUpload($id: UUID!) {
        mediaUploadStatus(uploadId: $id) { mediaId }
      }`,
      variables: { id: upload },
    },
  });
  const body: unknown = await result.json();
  await assertMediaAndRetire(page, origin, completedMediaId(body));
  await assertRejectedImage(page);
  const region = page.getByRole("region", { name: "Upload media", exact: true });
  await region.getByRole("button", { name: "New upload", exact: true }).click();
  await prepareBrowserUpload(page, "browser-picker.png");
  await region.getByRole("button", { name: "Upload image", exact: true }).click();
  await region.getByText("Media is ready.", { exact: true }).waitFor();
  await verifyGIFUpload(page, origin);
  await page.goto(new URL("/admin/", origin).href);
  await page.getByText("Signed in as editor", { exact: true }).waitFor();
}

async function prepareBrowserUpload(page: Page, filename = "browser-upload.png") {
  const region = page.getByRole("region", { name: "Upload media", exact: true });
  await region.waitFor();
  const encoded = await page.evaluate(() => {
    const image = document.createElement("canvas");
    image.width = 3;
    image.height = 2;
    return image.toDataURL("image/png").split(",")[1] ?? "";
  });
  await region.getByLabel("Upload language").selectOption("UK_UA");
  await region.getByLabel("Image file").setInputFiles({
    name: filename,
    mimeType: "image/png",
    buffer: Buffer.from(encoded, "base64"),
  });
  await region.getByLabel("Alternative text", { exact: true }).fill("Кіт із браузера");
}

async function retryCommittedFinalization(page: Page, origin: URL) {
  const endpoint = new URL("/graphql", origin).href;
  const commands: string[] = [];
  let transfers = 0;
  function transferred(request: import("playwright").Request) {
    if (request.method() === "PUT") {
      transfers += 1;
      if (request.headers()["cookie"] !== undefined) {
        throw new Error("Object upload must omit cookies");
      }
    }
  }
  async function intercept(route: import("playwright").Route) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation FinalizeAdminMediaUpload")) {
      await route.continue();
      return;
    }
    commands.push(body);
    const response = await route.fetch();
    if (commands.length === 1) {
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  }
  await page.route(endpoint, intercept);
  page.on("request", transferred);
  try {
    const region = page.getByRole("region", { name: "Upload media", exact: true });
    await region.getByRole("button", { name: "Upload image", exact: true }).click();
    await region.getByText("Upload outcome unknown. Retry the same file.").waitFor();
    await region.getByRole("button", { name: "Retry upload", exact: true }).click();
    await region.getByText("Media is ready.", { exact: true }).waitFor();
    if (commands.length !== 2 || commands[0] !== commands[1] || transfers !== 1) {
      throw new Error("Finalize retry must preserve the command and not upload another object");
    }
  } finally {
    await page.unroute(endpoint, intercept);
    page.off("request", transferred);
  }
}

async function assertMediaAndRetire(page: Page, origin: URL, mediaId: string) {
  const endpoint = new URL("/graphql", origin).href;
  const metadata = await page.request.post(endpoint, {
    headers: { origin: origin.origin },
    data: {
      query: `query BrowserUploadedText($id: UUID!) {
        publicMedia(input: { id: $id, locale: UK_UA }) { id alt width height }
      }`,
      variables: { id: mediaId },
    },
  });
  const text = await metadata.text();
  if (
    !(
      text.includes('"alt":"Кіт із браузера"') &&
      text.includes('"width":3') &&
      text.includes('"height":2')
    )
  ) {
    throw new Error("Worker must preserve localized text and verify actual image dimensions");
  }
  await verifyMediaText(page, origin, mediaId);
  await verifyMediaDeletion(page, origin, mediaId);
}

async function assertRejectedImage(page: Page) {
  const region = page.getByRole("region", { name: "Upload media", exact: true });
  await region.getByRole("button", { name: "New upload", exact: true }).click();
  await region.getByLabel("Image file").setInputFiles({
    name: "invalid.png",
    mimeType: "image/png",
    buffer: Buffer.from("not an image"),
  });
  await region.getByLabel("Alternative text", { exact: true }).fill("Invalid image fixture");
  await region.getByRole("button", { name: "Upload image", exact: true }).click();
  await region.getByText("Image verification failed. Start a new upload.").waitFor();
}

function completedMediaId(value: unknown): string {
  if (typeof value !== "object" || value === null || !("data" in value)) {
    throw new Error("Missing upload response");
  }
  const { data } = value;
  if (typeof data !== "object" || data === null || !("mediaUploadStatus" in data)) {
    throw new Error("Missing upload status");
  }
  const status = data.mediaUploadStatus;
  if (
    typeof status !== "object" ||
    status === null ||
    !("mediaId" in status) ||
    typeof status.mediaId !== "string"
  ) {
    throw new Error("Missing committed media identity");
  }
  return status.mediaId;
}

export { verifyMediaUpload };
