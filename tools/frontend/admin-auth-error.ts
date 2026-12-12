type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
const httpNotFound = 404;
const errorPath = "/auth/self-service/errors";
const browserTimeoutMs = 5000;
type Page = Awaited<ReturnType<Browser["newPage"]>>;

async function verifyAuthError(browser: Browser, origin: URL): Promise<void> {
  const page = await browser.newPage();
  page.setDefaultTimeout(browserTimeoutMs);
  try {
    const requests: string[] = [];
    page.on("request", (request) => {
      if (new URL(request.url()).pathname === errorPath) {
        requests.push(request.method());
      }
    });

    const message = "Sign-in error details are unavailable. Start again from the sign-in page.";
    await page.goto(new URL("/admin/auth-error/?id=invalid", origin).href);
    await page.getByText(message).waitFor();
    if (requests.length > 0) {
      throw new Error("Malformed error ID reached the gateway");
    }

    const unknown = "/admin/auth-error/?id=019f3850-0000-7000-8000-000000000015";
    const [reply] = await Promise.all([
      page.waitForResponse((response) => new URL(response.url()).pathname === errorPath),
      page.goto(new URL(unknown, origin).href),
    ]);
    if (reply.status() !== httpNotFound || requests.join(",") !== "GET") {
      throw new Error("Expected one same-origin lookup of the missing error");
    }
    await page.getByText(message).waitFor();
    await page.getByRole("link", { name: "Back to sign in" }).click();
    await page.waitForURL(new URL("/admin/login/", origin).href);
    await verifyPersistedError(page, origin);
  } finally {
    await page.close();
  }
}

async function verifyPersistedError(page: Page, origin: URL): Promise<void> {
  const login = new URL("/auth/self-service/login/browser?login_challenge=", origin);
  const [reply] = await Promise.all([
    page.waitForResponse((response) => new URL(response.url()).pathname === errorPath),
    page.goto(login.href, { timeout: browserTimeoutMs }),
  ]);
  const redirected = new URL(page.url());
  const lookup = new URL(reply.url());
  const id = redirected.searchParams.get("id");
  if (
    !reply.ok() ||
    redirected.origin !== origin.origin ||
    redirected.pathname !== "/admin/auth-error/" ||
    lookup.origin !== origin.origin ||
    id === null ||
    lookup.searchParams.get("id") !== id
  ) {
    throw new Error("Expected the browser to load the persisted Kratos error on the same origin");
  }

  const reason = "refusing to parse login_challenge";
  if (!(await reply.text()).includes(reason)) {
    throw new Error("Kratos did not return the expected login flow error");
  }
  await page.getByText("The sign-in request could not be completed.", { exact: false }).waitFor();
  if ((await page.getByText(reason, { exact: false }).count()) !== 0) {
    throw new Error("Provider error details appeared in the admin");
  }
  await page.getByRole("link", { name: "Back to sign in" }).click();
  await page.waitForURL(new URL("/admin/login/", origin).href);
}

export { verifyAuthError };
