type Page = import("playwright").Page;
type Locator = import("playwright").Locator;
type Route = import("playwright").Route;
const objects = /\/blobs\/sha256\/.+\?.*X-Amz-Signature=/u;

async function verifyMediaPreview(page: Page, selected: Locator): Promise<void> {
  const endpoint = new URL("/graphql", page.url()).href;
  let dropped = false;
  async function discardGrant(route: Route) {
    if (route.request().postData()?.includes("query MediaPreviewDownload") === true && !dropped) {
      dropped = true;
      const reply = await route.fetch();
      await reply.dispose();
      await route.abort();
    } else {
      await route.continue();
    }
  }
  await page.route(endpoint, discardGrant);
  const requests: string[] = [];
  let grants = 0;
  function observe(request: import("playwright").Request) {
    if (request.postData()?.includes("query MediaPreviewDownload") === true) {
      grants += 1;
    }
  }
  page.on("request", observe);
  async function intercept(route: Route) {
    const request = route.request();
    requests.push(request.url());
    const headers = request.headers();
    if (headers["cookie"] !== undefined || headers["referer"] !== undefined) {
      throw new Error("Direct image delivery must omit CMS cookies and referrer");
    }
    if (requests.length === 1) {
      await route.abort();
    } else {
      await route.continue();
    }
  }
  await page.route(objects, intercept);
  try {
    await selected.getByRole("button", { name: "Preview image", exact: true }).click();
    await selected.getByText("Image preview is unavailable. Try again.").waitFor();
    await selected.getByRole("button", { name: "Retry image", exact: true }).click();
    await selected.getByText("Image could not be loaded. Request a fresh image URL.").waitFor();
    await selected.getByRole("button", { name: "Retry image", exact: true }).click();
    const image = selected.getByRole("img");
    await image.scrollIntoViewIfNeeded();
    await selected.getByText("Image loaded.", { exact: true }).waitFor();
    const dimensions = await image.evaluate((element) => {
      if (!(element instanceof HTMLImageElement)) {
        throw new Error("Expected a native static-export image element");
      }
      return [element.naturalWidth, element.naturalHeight];
    });
    if (requests.length !== 2 || grants !== 3 || dimensions[0] !== 3 || dimensions[1] !== 2) {
      throw new Error("A fresh direct S3 read must display the actual verified PNG after retry");
    }
    const objectUrl = new URL(requests[1] ?? "");
    if (objectUrl.origin === new URL(page.url()).origin) {
      throw new Error("The API must not proxy image bytes");
    }
  } finally {
    await page.unroute(objects, intercept);
    await page.unroute(endpoint, discardGrant);
    page.off("request", observe);
  }
}

export { verifyMediaPreview };
