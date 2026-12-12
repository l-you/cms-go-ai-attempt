type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Page = Awaited<ReturnType<Browser["newPage"]>>;

async function verifyMediaLibrary(page: Page, origin: URL): Promise<void> {
  await page.getByRole("link", { name: "Media library", exact: true }).click();
  await page.waitForURL(new URL("/admin/media/", origin).href);
  const library = page.getByRole("region", { name: "Media library", exact: true });
  const language = library.getByLabel("Media language");
  await library.getByText("Ein Kater", { exact: true }).waitFor();
  if ((await language.inputValue()) !== "DE_DE") {
    throw new Error("Media library must use the registry default locale");
  }
  const files = library.getByRole("table", { name: "Media files" });
  if ((await files.getByRole("row").count()) !== 21) {
    throw new Error("Expected twenty media records on the first page");
  }
  await library.getByRole("button", { name: "Next page", exact: true }).click();
  await library.getByRole("button", { name: "First page", exact: true }).waitFor();
  await page.waitForFunction(
    () => document.querySelectorAll('[data-slot="media-index"] tbody tr').length === 1,
  );
  await language.selectOption("UK_UA");
  await library.getByText("fixture.png", { exact: true }).waitFor();
  if ((await library.getByRole("button", { name: "First page", exact: true }).count()) !== 0) {
    throw new Error("Changing the media locale must reset pagination");
  }
  if ((await files.getByText("No translation", { exact: true }).count()) !== 20) {
    throw new Error("Media labels must use the exact selected locale");
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark" });
  const fits = await page.evaluate(
    () => document.documentElement.scrollWidth <= document.documentElement.clientWidth,
  );
  if (!fits) {
    throw new Error("Media library overflows the narrow viewport");
  }
  const { AxeBuilder } = await import("@axe-core/playwright");
  const { violations } = await new AxeBuilder({ page }).analyze();
  if (violations.some(({ impact }) => impact === "serious" || impact === "critical")) {
    throw new Error("Media library has blocking accessibility violations");
  }
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto(new URL("/admin/", origin).href);
  await page.getByText("Signed in as editor", { exact: true }).waitFor();
}

export { verifyMediaLibrary };
