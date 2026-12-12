import { type DefaultTreeAdapterTypes, defaultTreeAdapter, parse } from "parse5";

const maxEntries = 1024;
const kibibyte = 1024;
const mebibyte = 1_048_576;
const maxHtmlKiB = 512;
const maxAssetMiB = 32;
const maxManifestKiB = 128;
const maxRouteLength = 160;
const maxPathLength = 240;
const hexRadix = 16;
const invalidFileCharacter = /[^a-zA-Z0-9._/-]/u;
const maxScripts = 32;
const htmlNamespace = "http://www.w3.org/1999/xhtml";
const staticPrefix = "_next/static/";
const segmentPayload = /^__next\.[a-zA-Z0-9_.-]*\.txt$/u;
const encoder = new TextEncoder();

type ReadExportFile = (file: string, limit: number) => Promise<ArrayBuffer>;
interface Page {
  sha256: string;
  scripts: string[];
}

interface Asset {
  file: string;
  sha256: string;
}

interface Manifest {
  pages: Record<string, Page>;
  assets: Asset[];
}

function validAsset(file: string, routes: readonly string[]): boolean {
  if (!validFile(file)) {
    return false;
  }

  if (file.endsWith(".txt")) {
    const slash = file.lastIndexOf("/") + 1;
    const name = file.slice(slash);
    const route = `/${file.slice(0, slash)}`;
    return (
      route !== "/404/" &&
      routes.includes(route) &&
      (name === "index.txt" || segmentPayload.test(name))
    );
  }

  return (
    file.startsWith(staticPrefix) &&
    [".js", ".css", ".woff2"].some((extension) => file.endsWith(extension))
  );
}

function validFile(file: string): boolean {
  return (
    file.length <= maxPathLength &&
    !invalidFileCharacter.test(file) &&
    file.split("/").every((part) => part !== "" && part !== "." && part !== "..")
  );
}

async function readBounded(
  read: ReadExportFile,
  file: string,
  limit: number,
): Promise<ArrayBuffer> {
  const body = await read(file, limit);
  if (body.byteLength === 0 || body.byteLength > limit) {
    throw new Error("Invalid static admin file size");
  }
  return body;
}

async function sha256(body: BufferSource): Promise<Uint8Array> {
  return new Uint8Array(await crypto.subtle.digest("SHA-256", body));
}

function hex(digest: Uint8Array): string {
  return Array.from(digest, (byte) => byte.toString(hexRadix).padStart(2, "0")).join("");
}

function* inlineScripts(html: string, assets: ReadonlySet<string>): Generator<string> {
  const document = parse(html, { scriptingEnabled: true });
  const pending: DefaultTreeAdapterTypes.ChildNode[] = document.childNodes.toReversed();

  for (let node = pending.pop(); node !== undefined; node = pending.pop()) {
    if (defaultTreeAdapter.isElementNode(node) && node.tagName === "script") {
      const text = scriptText(node, assets);
      if (text !== "") {
        yield text;
      }
    }
    if ("childNodes" in node) {
      for (const child of node.childNodes.toReversed()) {
        pending.push(child);
      }
    }
  }
}

function scriptText(element: DefaultTreeAdapterTypes.Element, assets: ReadonlySet<string>): string {
  const attributes = new Map(element.attrs.map(({ name, value }) => [name, value]));
  const type = (attributes.get("type") ?? "").toLowerCase();

  if (element.namespaceURI !== htmlNamespace || attributes.has("language")) {
    throw new Error("Unsupported static admin script element");
  }
  if (type === "application/json" || type === "application/ld+json") {
    return "";
  }
  if (!["", "module", "text/javascript", "application/javascript"].includes(type)) {
    throw new Error("Unsupported static admin script type");
  }

  const source = attributes.get("src");
  if (source !== undefined) {
    if (!assets.has(source)) {
      throw new Error("Unlisted static admin script source");
    }
    return "";
  }

  return element.childNodes
    .filter(defaultTreeAdapter.isTextNode)
    .map((node) => node.value)
    .join("");
}

async function buildPage(
  route: string,
  scriptAssets: ReadonlySet<string>,
  read: ReadExportFile,
): Promise<Page> {
  const file = `${route.slice(1)}index.html`;
  if (
    !(route.startsWith("/") && route.endsWith("/")) ||
    route.length > maxRouteLength ||
    !validFile(file)
  ) {
    throw new Error("Invalid static admin route");
  }

  const body = await readBounded(read, file, maxHtmlKiB * kibibyte);
  const text = new TextDecoder("utf-8", { fatal: true }).decode(body);
  const scripts = new Set(inlineScripts(text, scriptAssets));
  if (scripts.size > maxScripts) {
    throw new Error("Too many static admin inline scripts");
  }

  const hashes = await Promise.all(
    [...scripts].map(async (script) =>
      btoa(String.fromCharCode(...(await sha256(encoder.encode(script))))),
    ),
  );
  return { sha256: hex(await sha256(body)), scripts: hashes };
}

function readInOrder<Value>(
  files: readonly string[],
  read: (file: string) => Promise<Value>,
): Promise<Value[]> {
  const values: Value[] = [];
  // Keep at most one file body in flight, including when the export contains large assets.
  return files.toSorted().reduce(
    (previous, file) =>
      previous.then(async () => {
        values.push(await read(file));
        return values;
      }),
    Promise.resolve(values),
  );
}

export async function generateAdminManifest(
  routes: readonly string[],
  assets: readonly string[],
  read: ReadExportFile,
): Promise<Manifest> {
  if (!routes.includes("/")) {
    throw new Error("Static admin root route is required");
  }
  if (assets.length === 0 || routes.length + assets.length > maxEntries) {
    throw new Error("Invalid static admin asset or entry count");
  }
  if (new Set(routes).size !== routes.length || new Set(assets).size !== assets.length) {
    throw new Error("Duplicate static admin route or asset");
  }
  if (!assets.every((file) => validAsset(file, routes))) {
    throw new Error("Invalid static admin asset path");
  }

  const scriptAssets = new Set(
    assets.filter((file) => file.endsWith(".js")).map((file) => `/admin/${file}`),
  );
  const pages = await readInOrder(
    routes,
    async (route) => [route, await buildPage(route, scriptAssets, read)] as const,
  );
  const files = await readInOrder(assets, async (file) => {
    const body = await readBounded(read, file, maxAssetMiB * mebibyte);
    return { file, sha256: hex(await sha256(body)) };
  });

  const manifest: Manifest = { pages: Object.fromEntries(pages), assets: files };
  if (encoder.encode(JSON.stringify(manifest)).byteLength > maxManifestKiB * kibibyte) {
    throw new Error("Static admin manifest exceeds the runtime size limit");
  }
  return manifest;
}
