import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import process from "node:process";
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
const findings: SourceFinding[] = [];
let checkedFiles = 0;
const directories = ["."];

for (const directory of directories) {
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory() && !excludedDirectories.has(path)) {
      directories.push(path);
    }
    if (entry.isFile() && sourceExtension.test(path)) {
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
