import { readdirSync, readFileSync } from "node:fs";
import { open, readdir, writeFile } from "node:fs/promises";
import { join, relative } from "node:path";
import process from "node:process";
import { generateAdminManifest } from "./admin-manifest.ts";
import { checkSource, type SourceFinding } from "./source.ts";

const sourceExtension = /\.[cm]?[jt]sx?$/u;
const excludedDirectories = new Set([
  ".git",
  ".pnpm-store",
  "cms",
  "node_modules",
  "admin/node_modules",
  "admin/.next",
  "admin/out",
  "admin/src/generated",
  "bin",
  "coverage",
  "vendor",
]);
const adminExport = "admin/out";
const adminRoutes = [
  "/",
  "/404/",
  "/account/",
  "/auth-error/",
  "/login/",
  "/media/",
  "/recovery/",
  "/verification/",
] as const;
const assetExtension = /\.(?:js|css|woff2)$/u;

function verifySource(): void {
  const findings: SourceFinding[] = [];
  let checkedFiles = 0;
  const directories = ["."];

  for (const directory of directories) {
    for (const entry of readdirSync(directory, { withFileTypes: true })) {
      const path = join(directory, entry.name);
      if (entry.isDirectory() && !excludedDirectories.has(path)) {
        directories.push(path);
      }
      if (entry.isFile() && path !== "admin/next-env.d.ts" && sourceExtension.test(path)) {
        findings.push(...checkSource(path, readFileSync(path, "utf8")));
        checkedFiles += 1;
      }
    }
  }

  for (const finding of findings) {
    process.stderr.write(
      `${finding.path}:${finding.line}: source rule ${finding.rule}: ` +
        `${finding.actual} exceeds ${finding.maximum}\n`,
    );
  }

  process.stdout.write(`Checked ${checkedFiles} TypeScript source files.\n`);
  if (findings.length > 0) {
    process.exitCode = 1;
  }
}

async function readAdminFile(file: string, limit: number): Promise<ArrayBuffer> {
  const handle = await open(join(adminExport, file), "r");
  try {
    const stats = await handle.stat();
    if (!stats.isFile() || stats.size === 0 || stats.size > limit) {
      throw new Error("Invalid static admin file size");
    }

    const body = new Uint8Array(stats.size + 1);
    let offset = 0;
    while (offset < body.length) {
      const { bytesRead } = await handle.read(body, offset, body.length - offset, offset);
      if (bytesRead === 0) {
        break;
      }
      offset += bytesRead;
    }
    if (offset !== stats.size) {
      throw new Error("Static admin file changed during manifest generation");
    }
    return body.buffer.slice(0, offset);
  } finally {
    await handle.close();
  }
}

async function writeAdminManifest(): Promise<void> {
  const files = await readdir(join(adminExport, "_next/static"), {
    recursive: true,
    withFileTypes: true,
  });
  const assets = files
    .filter((entry) => entry.isFile() && assetExtension.test(entry.name))
    .map((entry) => relative(adminExport, join(entry.parentPath, entry.name)));
  const payloads = await Promise.all(
    adminRoutes
      .filter((route) => route !== "/404/")
      .map(async (route) => {
        const directory = route.slice(1);
        const entries = await readdir(join(adminExport, directory), { withFileTypes: true });
        return entries
          .filter((entry) => entry.isFile() && entry.name.endsWith(".txt"))
          .map((entry) => directory + entry.name);
      }),
  );
  const manifest = await generateAdminManifest(
    adminRoutes,
    [...assets, ...payloads.flat()],
    readAdminFile,
  );
  await writeFile(join(adminExport, "cms-admin.json"), JSON.stringify(manifest));
}

async function* browserCodes(): AsyncGenerator<string> {
  const maxFixtureCodeLength = 16;
  process.stdin.setEncoding("utf8");
  let value = "";
  for await (const chunk of process.stdin) {
    if (typeof chunk !== "string" || value.length + chunk.length > maxFixtureCodeLength) {
      throw new Error("Invalid browser fixture input");
    }
    value += chunk;
    const end = value.indexOf("\n");
    if (end >= 0) {
      yield value.slice(0, end);
      value = value.slice(end + 1);
    }
  }
}

async function readBrowserCode(codes: AsyncGenerator<string>): Promise<string> {
  const result = await codes.next();
  if (result.done === true) {
    throw new Error("Missing browser fixture code");
  }
  return result.value;
}

switch (process.argv[2]) {
  case undefined:
    verifySource();
    break;
  case "admin-manifest":
    await writeAdminManifest();
    break;
  case "admin-browser": {
    const {
      CMS_TEST_BROWSER_ORIGIN: endpoint,
      CMS_TEST_BROWSER_EMAIL: email,
      CMS_TEST_BROWSER_PASSWORD: password,
    } = process.env;
    if (endpoint === undefined || email === undefined || password === undefined) {
      throw new Error("Browser test requires the owned API endpoint");
    }
    const { verifyAdminInBrowser } = await import("./admin-browser.ts");
    const codes = browserCodes();
    await verifyAdminInBrowser(endpoint, { email, password }, () => readBrowserCode(codes));
    break;
  }
  default:
    throw new Error("Unknown frontend tool command");
}
