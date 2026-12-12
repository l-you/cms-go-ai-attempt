import { verifyTagHistory } from "./admin-tag-history.ts";

type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Page = Awaited<ReturnType<Browser["newPage"]>>;

async function verifyTagEditing(page: Page, origin: URL, identifier: string): Promise<void> {
  const list = page.getByRole("region", { name: "Tag list", exact: true });
  await list
    .getByRole("row")
    .filter({ hasText: identifier })
    .getByRole("button", { name: "Open tag details", exact: true })
    .click();
  const detail = list.getByRole("region", { name: "Tag details", exact: true });
  await detail.getByText("Shared version 1", { exact: true }).waitFor();
  await detail.getByText("Translation version 1", { exact: true }).waitFor();
  const other = await page.context().newPage();
  try {
    await other.goto(new URL("/admin/", origin).href);
    const otherList = other.getByRole("region", { name: "Tag list", exact: true });
    await otherList.getByLabel("Tag display language").selectOption("UK_UA");
    await otherList
      .getByRole("row")
      .filter({ hasText: identifier })
      .getByRole("button", { name: "Open tag details", exact: true })
      .click();
    const otherDetail = otherList.getByRole("region", { name: "Tag details", exact: true });
    await otherDetail.getByLabel("Tag translation title").fill("Newer tag title");
    await otherDetail.getByRole("button", { name: "Save tag title", exact: true }).click();
    await otherDetail.getByText("Translation version 2", { exact: true }).waitFor();
    const draft = detail.getByLabel("Tag translation title");
    await draft.fill("Older tag draft");
    await detail.getByRole("button", { name: "Save tag title", exact: true }).click();
    await detail.getByText("The tag title changed elsewhere. Review the current title.").waitFor();
    if ((await draft.inputValue()) !== "Older tag draft") {
      throw new Error("A stale tag write must preserve the entered draft");
    }
    await detail.getByText("Newer tag title", { exact: true }).waitFor();
    await detail.getByRole("button", { name: "Use current tag version for next save" }).click();
    await detail.getByRole("button", { name: "Save tag title", exact: true }).click();
    await detail.getByText("Translation version 3", { exact: true }).waitFor();
    await detail.getByText("Shared version 1", { exact: true }).waitFor();
  } finally {
    await other.close();
  }
  const renamed = `${identifier}_new`;
  await detail.getByLabel("Tag identifier value").fill(renamed);
  await detail.getByRole("button", { name: "Save tag identifier", exact: true }).click();
  await detail.getByText("Shared version 2", { exact: true }).waitFor();
  await detail.getByRole("button", { name: "Close tag details", exact: true }).click();
  await list.getByLabel("Tag display language").selectOption("DE_DE");
  await list
    .getByRole("row")
    .filter({ hasText: renamed })
    .getByRole("button", { name: "Open tag details", exact: true })
    .click();
  const translated = list.getByRole("region", { name: "Tag details", exact: true });
  await translated.getByLabel("Tag translation title").fill("Deutscher Tag");
  await translated.getByRole("button", { name: "Add tag translation", exact: true }).click();
  await translated.getByText("Translation version 1", { exact: true }).waitFor();
  await translated.getByText("Shared version 2", { exact: true }).waitFor();
  await verifyTagHistory(page, origin, renamed);
}

export { verifyTagEditing };
