import { verifyAccessibility, verifyAdminTheme } from "./admin-appearance.ts";
import { verifyAuthError } from "./admin-auth-error.ts";
import { verifyLogoutWaitsForCookieLock } from "./admin-cookie-lock.ts";
import { verifyExternalLinkCreation } from "./admin-link-creation.ts";
import { verifyMediaLibrary } from "./admin-media-library.ts";
import { verifyMediaUpload } from "./admin-media-upload.ts";
import { verifyPostEditor } from "./admin-post-editor.ts";
import { verifyTagCreation } from "./admin-tags.ts";
import { verifyBrowserEmail } from "./admin-verification.ts";

type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Context = Awaited<ReturnType<Browser["newContext"]>>;
type Page = Awaited<ReturnType<Context["newPage"]>>;
type BrowserContextOptions = NonNullable<Parameters<Browser["newContext"]>[0]>;

const httpOk = 200;
const httpNotFound = 404;
const adminProfiles = [
  { colorScheme: "dark", viewport: { width: 390, height: 844 } },
  { colorScheme: "light", viewport: { width: 1440, height: 900 } },
] as const satisfies readonly BrowserContextOptions[];

type LoginAccount = Readonly<{ email: string; password: string }>;

async function verifyAdminInBrowser(
  endpoint: string,
  account: LoginAccount,
  readCode: () => Promise<string>,
): Promise<void> {
  const origin = new URL(endpoint);
  if (
    origin.protocol !== "http:" ||
    origin.hostname !== "127.0.0.1" ||
    endpoint !== origin.origin
  ) {
    throw new Error("Browser test requires a loopback API origin");
  }

  async function verifyEditorialWorkflows(page: Page) {
    await verifyMediaUpload(page, origin);
    await verifyPostEditor(page);
  }

  const { chromium } = await import("playwright");
  const browser = await chromium.launch();
  try {
    await Promise.all(adminProfiles.map((profile) => verifyAdminProfile(browser, origin, profile)));
    await verifyBrowserLogin(browser, origin, account);
    await verifyBrowserRecovery(browser, origin, account, readCode);
    await verifyBrowserEmail(browser, origin, account.email, readCode);
    await verifyAuthError(browser, origin);
    await verifyBrowserLogin(browser, origin, resetAccount(account), verifyEditorialWorkflows);
  } finally {
    await browser.close();
  }
}

async function verifyAdminProfile(
  browser: Browser,
  origin: URL,
  profile: (typeof adminProfiles)[number],
): Promise<void> {
  const context = await browser.newContext(profile);
  try {
    const page = await context.newPage();
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    page.on("console", (message) => {
      if (message.type() === "error") {
        errors.push(message.text());
      }
    });

    const [viewerResponse, pageResponse] = await Promise.all([
      page.waitForResponse((reply) => reply.url() === new URL("/graphql", origin).href),
      page.goto(new URL("/admin/", origin).href),
    ]);
    if (pageResponse?.status() !== httpOk || !viewerResponse.ok()) {
      throw new Error("Admin page or session query failed");
    }

    const csp = await pageResponse.headerValue("content-security-policy");
    if (!csp?.includes("'sha256-") || csp.includes("'unsafe-inline'")) {
      throw new Error("Admin page did not receive the expected script CSP");
    }

    await page.getByText("Signed out", { exact: true }).waitFor();
    await verifyAdminTheme(page, profile.colorScheme);
    await page.keyboard.press("Tab");
    await page.keyboard.press("Enter");
    const main = page.getByRole("main");
    if (!(await main.evaluate((element) => element === document.activeElement))) {
      throw new Error("Skip link did not move keyboard focus to the main content");
    }
    if (errors.length > 0) {
      throw new Error(errors.join("\n"));
    }

    await verifyAccessibility(page);

    const missing = await page.goto(new URL("/admin/unknown/", origin).href);
    if (missing?.status() !== httpNotFound) {
      throw new Error("Missing admin page did not return HTTP 404");
    }
    await page.getByRole("heading", { name: "Page not found" }).waitFor();
  } finally {
    await context.close();
  }
}

async function verifyBrowserLogin(
  browser: Browser,
  origin: URL,
  account: LoginAccount,
  verifyPost?: (page: Page) => Promise<void>,
) {
  const context = await browser.newContext();
  const page = await context.newPage();
  const loginTimeoutMs = 5000;
  page.setDefaultTimeout(loginTimeoutMs);
  let step = "open";
  const flowStatuses: string[] = [];
  try {
    await page.goto(new URL("/admin/", origin).href);
    page.on("response", (reply) => {
      if (new URL(reply.url()).pathname.startsWith("/auth/self-service/login")) {
        flowStatuses.push(String(reply.status()));
      }
    });
    page.on("requestfailed", (request) => {
      if (new URL(request.url()).pathname.startsWith("/auth/self-service/login")) {
        flowStatuses.push(request.failure()?.errorText ?? "request failed");
      }
    });
    await page.getByRole("link", { name: "Sign in" }).click();
    step = "form";
    await page.getByLabel("Email").fill(account.email);
    await page.getByLabel("Password").fill(`wrong-${account.password}`);
    await page.getByRole("button", { name: "Sign in" }).click();
    await page.getByText("The email or password was rejected.").waitFor();
    await page.getByLabel("Email").fill(account.email);
    await page.getByLabel("Password").fill(account.password);
    step = "submit";
    await page.getByRole("button", { name: "Sign in" }).click();
    await page.waitForURL(new URL("/admin/", origin).href);
    step = "viewer";
    await page.getByText("Signed in as editor", { exact: true }).waitFor();
    step = "external link";
    if (verifyPost === undefined) {
      await verifyTagCreation(page, origin);
      await verifyExternalLinkCreation(page, origin);
      await verifyMediaLibrary(page, origin);
    }
    step = "post editor";
    await verifyPost?.(page);
    step = "logout";
    const logoutPath = new URL("/auth/self-service/logout", origin);
    const [revoked] = await Promise.all([
      page.waitForResponse((reply) => {
        const target = new URL(reply.url());
        return target.origin === logoutPath.origin && target.pathname === logoutPath.pathname;
      }),
      verifyLogoutWaitsForCookieLock(page, origin),
    ]);
    const httpNoContent = 204;
    if (revoked.status() !== httpNoContent) {
      throw new Error("Ory did not confirm session revocation");
    }
    await page.getByText("Signed out", { exact: true }).waitFor();
    await page.reload();
    await page.getByText("Signed out", { exact: true }).waitFor();
  } catch (cause) {
    const status = await page.locator("output").allTextContents();
    throw new Error(`Login ${step}, flow ${flowStatuses.join(",")}: ${status.join(", ")}`, {
      cause,
    });
  } finally {
    await context.close();
  }
}

async function verifyBrowserRecovery(
  browser: Browser,
  origin: URL,
  account: LoginAccount,
  readCode: () => Promise<string>,
) {
  const page = await browser.newPage();
  const recoveryTimeoutMs = 5000;
  page.setDefaultTimeout(recoveryTimeoutMs);
  try {
    await page.goto(new URL("/admin/login/", origin).href);
    const originalDocument = await page.evaluateHandle(() => document);
    await page.getByRole("link", { name: "Forgot password?" }).click();
    await page.getByRole("heading", { name: "Reset your password" }).waitFor();
    const sameDocument = await originalDocument.evaluate((original) => original === document);
    if (!sameDocument) {
      throw new Error("Recovery navigation replaced the document");
    }
    await page.getByLabel("Email").fill(account.email);
    await page.getByRole("button", { name: "Send recovery code" }).click();
    await page.getByText("Check your email for a recovery code.").waitFor();
    await page.getByLabel("Recovery code").fill(await readCode());
    await page.getByRole("button", { name: "Verify code" }).click();
    const updatedAccount = resetAccount(account);
    await page.getByLabel("New password").fill(updatedAccount.password);
    await page.getByRole("button", { name: "Save password" }).click();
    await page.waitForURL(new URL("/admin/", origin).href);
    await page.getByText("Signed in as editor", { exact: true }).waitFor();
    await verifyBrowserLogin(browser, origin, updatedAccount);
  } catch (cause) {
    throw new Error("The browser did not complete the recovery email request", { cause });
  } finally {
    await page.close();
  }
}

function resetAccount(account: LoginAccount): LoginAccount {
  return { email: account.email, password: `reset-${account.password}` };
}

export { verifyAdminInBrowser };
