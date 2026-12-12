type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Page = Awaited<ReturnType<Browser["newPage"]>>;

async function verifyLogoutWaitsForCookieLock(page: Page, origin: URL): Promise<void> {
  const otherTab = await page.context().newPage();
  const lockName = "revotale-cms-ory-cookies";
  const releaseEvent = "release-auth-test-lock";
  const timeout = 3000;
  const polling = 25;
  try {
    await otherTab.goto(new URL("/admin/", origin).href);
    await otherTab.getByText("Signed in as editor", { exact: true }).waitFor({ timeout });
    await otherTab.evaluate(
      ({ name, release }) => {
        navigator.locks.request(
          name,
          () =>
            new Promise<void>((resolve) => {
              addEventListener(release, () => resolve(), { once: true });
            }),
        );
      },
      { name: lockName, release: releaseEvent },
    );
    await otherTab.waitForFunction(
      async (name) => (await navigator.locks.query()).held?.some((lock) => lock.name === name),
      lockName,
      { timeout, polling },
    );
    await page.bringToFront();
    await page.getByRole("button", { name: "Sign out" }).click();
    await page.waitForFunction(
      async (name) => (await navigator.locks.query()).pending?.some((lock) => lock.name === name),
      lockName,
      { timeout, polling },
    );
    await otherTab.evaluate((release) => dispatchEvent(new Event(release)), releaseEvent);
    await page.getByText("Signed out", { exact: true }).waitFor({ timeout });
    await otherTab.evaluate(() => dispatchEvent(new Event("focus")));
    await otherTab.getByText("Signed out", { exact: true }).waitFor({ timeout });
  } finally {
    await otherTab.close();
  }
}

export { verifyLogoutWaitsForCookieLock };
