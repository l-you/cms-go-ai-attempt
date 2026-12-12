type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;

async function verifyBrowserEmail(
  browser: Browser,
  origin: URL,
  email: string,
  readCode: () => Promise<string>,
) {
  const page = await browser.newPage();
  const verificationTimeoutMs = 5000;
  page.setDefaultTimeout(verificationTimeoutMs);
  let stage = "request";
  const replies: number[] = [];
  page.on("response", (reply) => {
    if (new URL(reply.url()).pathname.startsWith("/auth/self-service/verification")) {
      replies.push(reply.status());
    }
  });
  try {
    await page.goto(new URL("/admin/verification/", origin).href);
    await page.getByLabel("Email").fill(email);
    await page.getByRole("button", { name: "Send verification code" }).click();
    await page.getByLabel("Verification code").waitFor();
    stage = "redeem";
    await page.getByLabel("Verification code").fill(await readCode());
    // The preceding recovery and settings submissions share the account quota.
    const accountQuotaRefillMs = 6000;
    await new Promise<void>((resolve) => globalThis.setTimeout(resolve, accountQuotaRefillMs));
    await page.getByRole("button", { name: "Verify code" }).click();
    await page.waitForURL(new URL("/admin/", origin).href);
  } catch {
    const location = new URL(page.url()).pathname;
    throw new Error(`Email verification failed at ${stage} on ${location} (${replies.join(",")})`);
  } finally {
    await page.close();
  }
}

export { verifyBrowserEmail };
