import {
  type BrowserFlowKind,
  browserFlowAction,
  type FlowId,
  parseFlowId,
} from "./flow-targets.ts";

type FieldName = "csrf_token" | "method" | "identifier" | "email" | "password" | "code";
type FieldType = "hidden" | "submit" | "text" | "email" | "password";

type BrowserField = Readonly<{
  name: FieldName;
  type: FieldType;
  required: boolean;
  disabled: boolean;
  submitValue: string | null;
}>;

type BrowserForm = Readonly<{
  kind: BrowserFlowKind;
  id: FlowId;
  action: string;
  csrf: string;
  fields: readonly BrowserField[];
  rejected: boolean;
}>;

type ParsedField = Readonly<{ field: BrowserField; csrf: string }>;

const maxFields = 24;
const maxCsrfLength = 512;
const maxSubmitEmailLength = 254;

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function wireValue(object: Record<string, unknown>, key: string): unknown {
  return object[key];
}

function fieldType(name: unknown, type: unknown): type is FieldType {
  switch (name) {
    case "csrf_token":
      return type === "hidden";
    case "method":
      return type === "submit" || type === "hidden";
    case "identifier":
      return type === "text" || type === "email";
    case "email":
      return type === "text" || type === "email" || type === "submit";
    case "password":
      return type === "password";
    case "code":
      return type === "text";
    default:
      return false;
  }
}

function fieldName(name: unknown): name is FieldName {
  return (
    name === "csrf_token" ||
    name === "method" ||
    name === "identifier" ||
    name === "email" ||
    name === "password" ||
    name === "code"
  );
}

function fieldCsrf(name: FieldName, value: unknown): string | undefined {
  if (name !== "csrf_token") {
    return "";
  }

  if (typeof value === "string" && value.length > 0 && value.length <= maxCsrfLength) {
    return value;
  }
}

function submitValue(name: FieldName, type: FieldType, value: unknown): string | null {
  if (name === "method" && (value === "password" || value === "code")) {
    return value;
  }

  if (
    name === "email" &&
    type === "submit" &&
    typeof value === "string" &&
    value.length > 0 &&
    value.length <= maxSubmitEmailLength
  ) {
    return value;
  }

  return null;
}

function parseField(node: unknown): ParsedField | undefined {
  if (!isObject(node) || wireValue(node, "type") !== "input") {
    return;
  }

  const attrs = wireValue(node, "attributes");
  if (!isObject(attrs)) {
    return;
  }

  const name = wireValue(attrs, "name");
  const type = wireValue(attrs, "type");
  if (!(fieldName(name) && fieldType(name, type))) {
    return;
  }

  const value = wireValue(attrs, "value");
  const csrf = fieldCsrf(name, value);
  if (csrf === undefined) {
    return;
  }

  return {
    field: {
      name,
      type,
      required: wireValue(attrs, "required") === true,
      disabled: wireValue(attrs, "disabled") === true,
      submitValue: submitValue(name, type, value),
    },
    csrf,
  };
}

function parseFields(
  nodes: unknown,
): { fields: readonly BrowserField[]; csrf: string } | undefined {
  if (!Array.isArray(nodes) || nodes.length === 0 || nodes.length > maxFields) {
    return;
  }

  const fields: BrowserField[] = [];
  let csrf = "";

  for (const node of nodes) {
    const parsed = parseField(node);
    if (parsed === undefined) {
      return;
    }

    if (parsed.field.name === "csrf_token") {
      if (csrf !== "" || parsed.field.disabled) {
        return;
      }
      ({ csrf } = parsed);
    } else {
      fields.push(parsed.field);
    }
  }

  if (csrf !== "") {
    return { fields, csrf };
  }
}

function containsError(messages: unknown): boolean {
  return (
    Array.isArray(messages) &&
    messages.some((message: unknown) => isObject(message) && wireValue(message, "type") === "error")
  );
}

function parseBrowserForm(
  origin: string,
  kind: BrowserFlowKind,
  payload: unknown,
  rejected: boolean,
): BrowserForm | undefined {
  if (!isObject(payload) || wireValue(payload, "type") !== "browser") {
    return;
  }

  const ui = wireValue(payload, "ui");
  const id = parseFlowId(wireValue(payload, "id"));
  if (id === undefined || !isObject(ui) || wireValue(ui, "method") !== "POST") {
    return;
  }

  const action = browserFlowAction(origin, kind, id, wireValue(ui, "action"));
  const inputs = parseFields(wireValue(ui, "nodes"));
  if (action !== undefined && inputs !== undefined) {
    return {
      kind,
      id,
      action,
      ...inputs,
      rejected: rejected || containsError(wireValue(ui, "messages")),
    };
  }
}

export type { BrowserField, BrowserForm, FieldName };
export { isObject, parseBrowserForm, wireValue };
