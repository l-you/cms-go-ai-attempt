import { describe, expect, it } from "vitest";
import { generateAdminManifest } from "./admin-manifest.ts";

const encoder = new TextEncoder();
const script = "self.cms = 'é &amp;';";
function inline(source: string): string {
  return `<script>${source}</script>`;
}

const page = [
  "<!doctype html><html><head>",
  "<!-- ",
  inline("ignored()"),
  " -->",
  '<script type="application/json">{"not":"code"}</script>',
  "<noscript>",
  inline("disabled()"),
  "</noscript>",
  "<template>",
  inline("inert()"),
  "</template>",
  `<script>${script}\r\n</script>`,
  `<script>${script}\n</script>`,
  '<script src="/admin/_next/static/chunks/root.js" async></script>',
  "</head><body></body></html>",
].join("");

const js = "_next/static/chunks/root.js";
const css = "_next/static/style.css";

function readFixture(entries: ReadonlyMap<string, string>) {
  return (file: string) => {
    const source = entries.get(file);
    if (source === undefined) {
      return Promise.reject(new Error(`Missing fixture file: ${file}`));
    }
    return Promise.resolve(encoder.encode(source).buffer);
  };
}

function rootFixture(html: string) {
  return readFixture(
    new Map([
      ["index.html", html],
      [js, "/* asset */"],
    ]),
  );
}

async function expectedDigest(source: string, format: "hex" | "base64") {
  const digest = await crypto.subtle.digest("SHA-256", encoder.encode(source));
  return Buffer.from(digest).toString(format);
}

describe("static admin manifest", () => {
  it("hashes original files and only browser-parsed executable inline text", async () => {
    const read = readFixture(
      new Map([
        ["index.html", page],
        ["login/index.html", "<p>Login</p>"],
        [js, "JS"],
        [css, "CSS"],
      ]),
    );
    const manifest = await generateAdminManifest(["/login/", "/"], [css, js], read);

    expect(manifest).toEqual({
      pages: {
        "/": {
          sha256: await expectedDigest(page, "hex"),
          scripts: [await expectedDigest(`${script}\n`, "base64")],
        },
        "/login/": { sha256: await expectedDigest("<p>Login</p>", "hex"), scripts: [] },
      },
      assets: [
        { file: js, sha256: await expectedDigest("JS", "hex") },
        { file: css, sha256: await expectedDigest("CSS", "hex") },
      ],
    });
    expect(JSON.stringify(manifest)).toBe(
      JSON.stringify(await generateAdminManifest(["/", "/login/"], [js, css], read)),
    );
  });

  it.each(["//example.test/script.js", "/graphql", "/admin/_next/static/unlisted.js", ""])(
    "rejects script sources outside the listed admin assets (%s)",
    async (source) => {
      const read = rootFixture(`<script src="${source}"></script>`);
      await expect(generateAdminManifest(["/"], [js], read)).rejects.toThrow("script source");
    },
  );

  it.each(["/login", "//", "/../", "/with%20space/", "/a//b/", "/a/./"])(
    "rejects noncanonical routes (%s)",
    async (route) => {
      await expect(generateAdminManifest(["/", route], [js], rootFixture(page))).rejects.toThrow(
        "route",
      );
    },
  );

  it("hashes module scripts and keeps event attributes outside the policy", async () => {
    const module = "globalThis.cms = true;";
    const read = rootFixture(
      `<script type="module">${module}</script><button onclick="wrong()">Click</button>`,
    );
    const result = await generateAdminManifest(["/"], [js], read);
    expect(result).toMatchObject({
      pages: { "/": { scripts: [await expectedDigest(module, "base64")] } },
    });
  });

  it.each(["importmap", "speculationrules"])("rejects unsupported script type %s", async (type) => {
    const read = rootFixture(`<script type="${type}">{}</script>`);
    await expect(generateAdminManifest(["/"], [js], read)).rejects.toThrow("script type");
  });

  it.each([
    "_next/static/../out.js",
    "public/main.js",
    "_next/static/index.html",
    "private.txt",
    "unlisted/index.txt",
    "404/index.txt",
  ])("rejects assets outside the Go allowlist (%s)", async (asset) => {
    await expect(generateAdminManifest(["/"], [asset], rootFixture(page))).rejects.toThrow(
      "asset path",
    );
  });
});

describe("static admin manifest limits", () => {
  it("rejects a manifest whose encoded bytes exceed the Go limit", async () => {
    const numberOfAssets = 800;
    const nameLength = 100;
    const assets = Array.from(
      { length: numberOfAssets },
      (_, index) => `_next/static/${"a".repeat(nameLength)}-${index}.js`,
    );
    function read() {
      return Promise.resolve(encoder.encode("a").buffer);
    }
    await expect(generateAdminManifest(["/"], assets, read)).rejects.toThrow("size limit");
  });

  it("rejects invalid UTF-8 instead of hashing replacement characters", async () => {
    const incompleteLeadByte = 0xc3;
    const asciiLeftParenthesis = 0x28;
    const malformedUtf8 = [incompleteLeadByte, asciiLeftParenthesis];
    function read() {
      return Promise.resolve(new Uint8Array(malformedUtf8).buffer);
    }
    await expect(generateAdminManifest(["/"], [js], read)).rejects.toThrow();
  });

  it("rejects duplicate entries and missing required files", async () => {
    const read = rootFixture(page);
    await expect(generateAdminManifest(["/", "/"], [js], read)).rejects.toThrow("Duplicate");
    await expect(generateAdminManifest(["/"], [js, js], read)).rejects.toThrow("Duplicate");
    await expect(generateAdminManifest(["/login/"], [js], read)).rejects.toThrow("root");
    await expect(generateAdminManifest(["/"], [], read)).rejects.toThrow("asset");
    await expect(generateAdminManifest(["/", "/login/"], [js], read)).rejects.toThrow("Missing");
  });

  it("rejects script counts and file sizes that Go cannot serve", async () => {
    const html = Array.from({ length: 33 }, (_, index) => `<script>f(${index})</script>`).join("");
    await expect(generateAdminManifest(["/"], [js], rootFixture(html))).rejects.toThrow("scripts");
    const oneByteOverPageLimit = 524_289;
    const large = rootFixture("a".repeat(oneByteOverPageLimit));
    await expect(generateAdminManifest(["/"], [js], large)).rejects.toThrow("file size");
  });
});
