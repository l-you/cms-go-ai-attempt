import { isObject, jsonMediaType, requestOptions, wireValue } from "./browser-wire.ts";
import { type FlowId, parseFlowId } from "./flow-targets.ts";

type Principal = Readonly<{ id: FlowId; role: "OWNER" | "EDITOR" }>;

type ViewerState =
  | Readonly<{ kind: "authenticated"; principal: Principal }>
  | Readonly<{ kind: "anonymous" }>
  | Readonly<{ kind: "unavailable" }>
  | Readonly<{ kind: "canceled" }>;

type LogoutState = "anonymous" | "unavailable" | "canceled";

const viewerQuery = "query AdminViewer { viewer { id role } }";
const unauthorizedStatus = 401;
const logoutSuccessStatus = 204;
const logoutAction = "/auth/self-service/logout";
const minimumNonceLength = 32;
const maximumNonceLength = 80;
const forbiddenNonceCharacter = /[^A-Za-z0-9_-]/u;
const uuidVersionOffset = 14;

function canceledOrUnavailable(signal: AbortSignal | undefined): "canceled" | "unavailable" {
  if (signal?.aborted === true) {
    return "canceled";
  }
  return "unavailable";
}

function isUnauthorizedError(error: unknown): boolean {
  if (!isObject(error)) {
    return false;
  }

  const extensions = wireValue(error, "extensions");
  return isObject(extensions) && wireValue(extensions, "code") === "UNAUTHENTICATED";
}

function parseViewer(payload: unknown): ViewerState {
  if (!isObject(payload)) {
    return { kind: "unavailable" };
  }

  const errors = wireValue(payload, "errors");
  if (errors !== undefined) {
    if (Array.isArray(errors) && errors.length > 0 && errors.every(isUnauthorizedError)) {
      return { kind: "anonymous" };
    }
    return { kind: "unavailable" };
  }

  const data = wireValue(payload, "data");
  if (!isObject(data)) {
    return { kind: "unavailable" };
  }

  const viewer = wireValue(data, "viewer");
  if (viewer === null) {
    return { kind: "anonymous" };
  }
  if (!isObject(viewer)) {
    return { kind: "unavailable" };
  }

  const id = parseFlowId(wireValue(viewer, "id"));
  const role = wireValue(viewer, "role");
  if (id?.[uuidVersionOffset] === "7" && (role === "OWNER" || role === "EDITOR")) {
    return { kind: "authenticated", principal: { id, role } };
  }
  return { kind: "unavailable" };
}

async function readViewer(request: typeof fetch, signal?: AbortSignal): Promise<ViewerState> {
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");

  try {
    const response = await request("/graphql", {
      ...options,
      method: "POST",
      body: JSON.stringify({ query: viewerQuery }),
    });
    if (response.status === unauthorizedStatus) {
      return { kind: "anonymous" };
    }

    const mime = jsonMediaType(response);
    if (
      !(
        response.ok &&
        (mime === "application/json" || mime === "application/graphql-response+json")
      )
    ) {
      return { kind: "unavailable" };
    }

    const payload: unknown = await response.json();
    return parseViewer(payload);
  } catch {
    return { kind: canceledOrUnavailable(signal) };
  }
}

function logoutPath(origin: string, payload: unknown): string | undefined {
  if (!isObject(payload)) {
    return;
  }

  const nonce = wireValue(payload, "logout_token");
  if (
    typeof nonce !== "string" ||
    nonce.length < minimumNonceLength ||
    nonce.length > maximumNonceLength ||
    forbiddenNonceCharacter.test(nonce)
  ) {
    return;
  }

  const path = `${logoutAction}?token=${nonce}`;
  if (wireValue(payload, "logout_url") === origin + path) {
    return path;
  }
}

async function revokeBrowserSession(
  origin: string,
  request: typeof fetch,
  signal?: AbortSignal,
): Promise<LogoutState> {
  const options = requestOptions(signal);

  try {
    const begin = await request(`${logoutAction}/browser`, options);
    if (begin.status === unauthorizedStatus) {
      return "anonymous";
    }
    if (!begin.ok || jsonMediaType(begin) !== "application/json") {
      return "unavailable";
    }

    const payload: unknown = await begin.json();
    const path = logoutPath(origin, payload);
    if (path === undefined) {
      return "unavailable";
    }

    const result = await request(path, options);
    if (result.status === logoutSuccessStatus || result.status === unauthorizedStatus) {
      return "anonymous";
    }
    return "unavailable";
  } catch {
    return canceledOrUnavailable(signal);
  }
}

export type { Principal, ViewerState };
export { readViewer, revokeBrowserSession };
