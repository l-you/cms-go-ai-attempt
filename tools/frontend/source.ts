import ts from "typescript";

const rules = {
  fileLength: 1,
  lineLength: 2,
  functionLength: 3,
  suppression: 4,
  language: 5,
} as const;

interface SourceFinding {
  readonly path: string;
  readonly line: number;
  readonly rule: (typeof rules)[keyof typeof rules];
  readonly actual: number;
  readonly maximum: number;
}

const maxFileLines = 250;
const maxLineColumns = 100;
const maxFunctionLines = 80;
const javascriptExtension = /\.[cm]?jsx?$/u;
const newline = /\r?\n/u;
const suppressionDirective = /@ts-(?:ignore|expect-error|nocheck)|biome-ignore/u;

function checkSource(path: string, source: string): SourceFinding[] {
  if (javascriptExtension.test(path)) {
    return [{ path, line: 1, rule: rules.language, actual: 1, maximum: 0 }];
  }
  const lines = source.split(newline);
  if (lines.at(-1) === "") {
    lines.pop();
  }
  const findings: SourceFinding[] = [];
  if (lines.length > maxFileLines) {
    findings.push({
      path,
      line: 1,
      rule: rules.fileLength,
      actual: lines.length,
      maximum: maxFileLines,
    });
  }
  for (const [index, line] of lines.entries()) {
    const columns = [...line].length;
    if (columns > maxLineColumns) {
      findings.push({
        path,
        line: index + 1,
        rule: rules.lineLength,
        actual: columns,
        maximum: maxLineColumns,
      });
    }
  }
  const file = ts.createSourceFile(path, source, ts.ScriptTarget.Latest, true);
  return [...findings, ...checkFunctions(path, file), ...checkComments(path, source, file)];
}

function checkFunctions(path: string, file: ts.SourceFile): SourceFinding[] {
  const findings: SourceFinding[] = [];
  const pending: ts.Node[] = [file];
  for (const node of pending) {
    if (ts.isFunctionLike(node)) {
      const start = file.getLineAndCharacterOfPosition(node.getStart(file)).line;
      const end = file.getLineAndCharacterOfPosition(node.getEnd() - 1).line;
      const length = end - start + 1;
      if (length > maxFunctionLines) {
        findings.push({
          path,
          line: start + 1,
          rule: rules.functionLength,
          actual: length,
          maximum: maxFunctionLines,
        });
      }
    }
    pending.push(...node.getChildren(file));
  }
  return findings;
}

function checkComments(path: string, source: string, file: ts.SourceFile): SourceFinding[] {
  const findings: SourceFinding[] = [];
  const pending: ts.Node[] = [file];
  const checked = new Set<number>();
  for (const node of pending) {
    const comments = [
      ...(ts.getLeadingCommentRanges(source, node.pos) ?? []),
      ...(ts.getTrailingCommentRanges(source, node.end) ?? []),
    ];
    for (const comment of comments) {
      if (
        !checked.has(comment.pos) &&
        suppressionDirective.test(source.slice(comment.pos, comment.end))
      ) {
        findings.push({
          path,
          line: file.getLineAndCharacterOfPosition(comment.pos).line + 1,
          rule: rules.suppression,
          actual: 1,
          maximum: 0,
        });
      }
      checked.add(comment.pos);
    }
    pending.push(...node.getChildren(file));
  }
  return findings;
}

export type { SourceFinding };
export { checkSource, rules };
