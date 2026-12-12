type Locator = import("playwright").Locator;
type Page = import("playwright").Page;
type Request = import("playwright").Request;

function isWithdrawal(request: Request): boolean {
  return request.postData()?.includes("mutation WithdrawPostLocale") === true;
}

async function verifyWithdrawalRetry(page: Page, publication: Locator, confirm: Locator) {
  let acceptedPayload: string | null = null;
  await page.route("**/graphql", async (route) => {
    if (!isWithdrawal(route.request())) {
      await route.continue();
      return;
    }
    acceptedPayload = route.request().postData();
    const committed = await route.fetch();
    const receipt = await committed.text();
    if (!(committed.ok() && receipt.includes('"__typename":"PostUnpublished"'))) {
      throw new Error("Native GraphQL did not commit the withdrawal");
    }
    await route.abort();
  });

  try {
    await confirm.click();
    await publication.getByText("Withdrawal outcome unknown. Retry the same command.").waitFor();
  } finally {
    await page.unroute("**/graphql");
  }

  const retried = page.waitForRequest(isWithdrawal);
  await publication.getByRole("button", { name: "Retry withdrawal" }).click();
  if (acceptedPayload === null || (await retried).postData() !== acceptedPayload) {
    throw new Error("The withdrawal retry changed the original command");
  }
}

async function verifyPostUnpublication(page: Page, editor: Locator): Promise<void> {
  const publication = editor.getByRole("region", { name: "Publication" });
  const begin = publication.getByRole("button", { name: "Unpublish DE_DE" });
  const confirm = publication.getByRole("button", { name: "Confirm unpublish" });
  await begin.click();
  await publication.getByRole("button", { name: "Cancel", exact: true }).click();
  await publication.getByText("DE_DE · Published", { exact: true }).waitFor();
  await begin.click();
  await verifyWithdrawalRetry(page, publication, confirm);
  await publication.getByText("Withdrawal accepted.", { exact: true }).waitFor();
  await publication.getByText("DE_DE · Unpublished", { exact: true }).waitFor();

  const publicRoute = await page.evaluate(async () => {
    const response = await fetch("/graphql", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        query: `{ publicPostBySlug(slug: "local-revision", locale: DE_DE) { post { title } } }`,
      }),
    });
    return response.text();
  });
  if (!publicRoute.includes('"publicPostBySlug":null')) {
    throw new Error("The withdrawn locale still resolves on its public route");
  }
}

export { verifyPostUnpublication };
