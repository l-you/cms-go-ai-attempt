type Page = import("playwright").Page;

async function verifyAdminTheme(page: Page, colorScheme: "dark" | "light"): Promise<void> {
  const layout = await page.evaluate((scheme) => {
    const canvas = document.createElement("canvas");
    const color = canvas.getContext("2d");
    if (color === null) {
      throw new Error("Browser color normalization is unavailable");
    }

    function sample(value: string): string {
      color?.clearRect(0, 0, 1, 1);
      if (color === null) {
        throw new Error("Browser color normalization is unavailable");
      }
      color.fillStyle = value;
      color.fillRect(0, 0, 1, 1);
      return color.getImageData(0, 0, 1, 1).data.join(",");
    }

    const palette = { dark: "oklch(0.145 0 0)", light: "oklch(1 0 0)" };
    return {
      background: sample(getComputedStyle(document.body).backgroundColor),
      expected: sample(palette[scheme]),
      fitsViewport: document.documentElement.scrollWidth <= document.documentElement.clientWidth,
    };
  }, colorScheme);
  if (layout.background !== layout.expected || !layout.fitsViewport) {
    throw new Error(`Unexpected ${colorScheme} admin layout: ${JSON.stringify(layout)}`);
  }
}

async function verifyAccessibility(page: Page): Promise<void> {
  const { AxeBuilder } = await import("@axe-core/playwright");
  const { violations } = await new AxeBuilder({ page }).analyze();
  const blocking = violations.filter(({ impact }) => impact === "serious" || impact === "critical");
  if (blocking.length > 0) {
    throw new Error(`Admin accessibility violations: ${blocking.map(({ id }) => id).join(", ")}`);
  }
}

export { verifyAccessibility, verifyAdminTheme };
