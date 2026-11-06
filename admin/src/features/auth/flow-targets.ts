type BrowserFlowKind = "login" | "recovery" | "settings" | "verification";

declare const flowIdBrand: unique symbol;

type FlowId = string & { readonly [flowIdBrand]: true };

const flowIdLength = 36;
const flowIdPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u;

function isFlowId(value: unknown): value is FlowId {
  return typeof value === "string" && value.length === flowIdLength && flowIdPattern.test(value);
}

function parseFlowId(value: unknown): FlowId | undefined {
  if (isFlowId(value)) {
    return value;
  }
}

function browserFlowAction(
  origin: string,
  kind: BrowserFlowKind,
  flow: FlowId,
  target: unknown,
): string | undefined {
  const action = `/auth/self-service/${kind}?flow=${flow}`;

  if (target === origin + action) {
    return action;
  }
}

function redirectParameter(path: string): "flow" | "id" | undefined {
  switch (path) {
    case "/admin/login":
    case "/admin/account":
    case "/admin/recovery":
    case "/admin/verification":
      return "flow";
    case "/admin/auth-error":
      return "id";
    default:
      return;
  }
}

function browserFlowRedirect(origin: string, target: unknown): string | undefined {
  if (typeof target !== "string" || !target.startsWith(`${origin}/`)) {
    return;
  }

  const [rawPath, query, extra] = target.slice(origin.length).split("?");
  if (rawPath === undefined || extra !== undefined) {
    return;
  }

  let path = rawPath;
  if (rawPath.endsWith("/")) {
    path = rawPath.slice(0, -1);
  }

  if (query === undefined) {
    if (path === "/admin" || path === "/admin/login") {
      return `${path}/`;
    }
    return;
  }

  const key = redirectParameter(path);
  if (key === undefined) {
    return;
  }

  const prefix = `${key}=`;
  if (!query.startsWith(prefix)) {
    return;
  }

  const flow = parseFlowId(query.slice(prefix.length));
  if (flow !== undefined) {
    return `${path}/?${key}=${flow}`;
  }
}

export type { BrowserFlowKind, FlowId };
export { browserFlowAction, browserFlowRedirect, parseFlowId };
