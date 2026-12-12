type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Page = Awaited<ReturnType<Browser["newPage"]>>;
type Locator = ReturnType<Page["getByRole"]>;

async function verifyMutationReplay(page: Page, mutation: string, interact: () => Promise<void>) {
  const endpoint = new URL("/graphql", page.url()).href;
  const attempts: { body: string; reply: string }[] = [];
  async function intercept(route: Parameters<Parameters<Page["route"]>[1]>[0]) {
    const body = route.request().postData();
    if (body === null || !body.includes(mutation)) {
      await route.continue();
      return;
    }
    const response = await route.fetch();
    attempts.push({ body, reply: await response.text() });
    if (attempts.length === 1) {
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  }

  await page.route(endpoint, intercept);
  try {
    await interact();
    const [first, retry] = attempts;
    if (attempts.length !== 2 || first?.body !== retry?.body || first?.reply !== retry?.reply) {
      throw new Error("Expected the original request and committed receipt to replay");
    }
  } finally {
    await page.unroute(endpoint, intercept);
  }
}

async function openRetirement(detail: Locator) {
  await detail.getByRole("button", { name: "Retire external link", exact: true }).click();
  const cancel = detail.getByRole("button", { name: "Cancel retirement" });
  if (!(await cancel.evaluate((element) => element === document.activeElement))) {
    throw new Error("Retirement confirmation must focus Cancel");
  }
  return cancel;
}

async function verifyExternalLinkRetirement(page: Page, detail: Locator): Promise<void> {
  await verifyMutationReplay(page, "mutation RetireEditorialLink", async () => {
    const cancel = await openRetirement(detail);
    await cancel.click();
    await openRetirement(detail);
    await detail.getByRole("button", { name: "Confirm retire external link" }).click();
    await detail.getByText("Retirement outcome unknown. Retry the same command.").waitFor();
    await detail.getByRole("button", { name: "Retry retirement" }).click();
    const status = detail.getByText("External link retired.", { exact: true });
    await status.waitFor();
    if (!(await status.evaluate((element) => element === document.activeElement))) {
      throw new Error("Successful retirement must focus the status");
    }
    await detail.getByText("Retired", { exact: true }).waitFor();
    await detail.getByRole("button", { name: "Retire external link", exact: true }).waitFor({
      state: "hidden",
    });
  });
}

async function verifyLostRestoreReply(page: Page, history: Locator): Promise<void> {
  await verifyMutationReplay(page, "mutation RestoreLinkRevision", async () => {
    await history.getByRole("button", { name: "Restore this revision" }).click();
    await history.getByRole("button", { name: "Confirm restore" }).click();
    await history.getByText("Restore outcome unknown. Retry the same command.").waitFor();
    await history.getByRole("button", { name: "Retry restore" }).click();
    await history.getByText("Revision restored.", { exact: true }).waitFor();
  });
}

export { verifyExternalLinkRetirement, verifyLostRestoreReply };
