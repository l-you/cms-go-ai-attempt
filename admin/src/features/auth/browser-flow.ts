import { type BrowserForm, parseBrowserForm } from "./browser-form.ts";
import { isObject, jsonMediaType, requestOptions, wireValue } from "./browser-wire.ts";
import {
  type BrowserFlowKind,
  browserFlowAction,
  browserFlowRedirect,
  type FlowId,
  parseFlowId,
} from "./flow-targets.ts";

type BrowserSubmission =
  | Readonly<{ kind: "login"; identifier: string; password: string }>
  | Readonly<{ kind: "settings"; password: string }>
  | Readonly<{ kind: "recovery-email" | "verification-email"; email: string }>
  | Readonly<{ kind: "recovery-code" | "verification-code"; code: string }>;

type SubmissionBody =
  | Readonly<{ method: "password"; identifier: string; password: string }>
  | Readonly<{ method: "password"; password: string }>
  | Readonly<{ method: "code"; email: string }>
  | Readonly<{ method: "code"; code: string }>;

type BrowserFlowError =
  | "canceled"
  | "unavailable"
  | "unauthenticated"
  | "forbidden"
  | "expired"
  | "rate-limited"
  | "invalid-flow";

type BrowserFlowResult =
  | Readonly<{ kind: "form"; form: BrowserForm }>
  | Readonly<{ kind: "redirect"; path: string }>
  | Readonly<{ kind: "completed" }>
  | Readonly<{ kind: "error"; code: BrowserFlowError }>;

type ClientContext = Readonly<{ origin: string; request: typeof fetch }>;
type Exchange = Readonly<{
  kind: BrowserFlowKind;
  path: string;
  signal?: AbortSignal | undefined;
  body?: string;
  flow?: FlowId;
}>;

const rejectedStatus = 400;
const unauthenticatedStatus = 401;
const forbiddenStatus = 403;
const missingStatus = 404;
const expiredStatus = 410;
const redirectStatus = 422;
const limitedStatus = 429;
const csrfKey = "csrf_token";

function failed(code: BrowserFlowError): BrowserFlowResult {
  return { kind: "error", code };
}

function failureCode(status: number): BrowserFlowError {
  switch (status) {
    case unauthenticatedStatus:
      return "unauthenticated";
    case forbiddenStatus:
      return "forbidden";
    case missingStatus:
    case expiredStatus:
      return "expired";
    case limitedStatus:
      return "rate-limited";
    default:
      return "unavailable";
  }
}

function submissionBody(
  kind: BrowserFlowKind,
  input: BrowserSubmission,
): SubmissionBody | undefined {
  switch (input.kind) {
    case "login":
      if (kind === input.kind) {
        return { method: "password", identifier: input.identifier, password: input.password };
      }
      return;
    case "settings":
      if (kind === input.kind) {
        return { method: "password", password: input.password };
      }
      return;
    case "recovery-email":
    case "verification-email":
      if (input.kind === `${kind}-email`) {
        return { method: "code", email: input.email };
      }
      return;
    case "recovery-code":
    case "verification-code":
      if (input.kind === `${kind}-code`) {
        return { method: "code", code: input.code };
      }
      return;
    default:
      return;
  }
}

function completed(kind: BrowserFlowKind, payload: Record<string, unknown>): boolean {
  if (kind === "login") {
    const session = wireValue(payload, "session");
    return isObject(session) && wireValue(session, "active") === true;
  }

  if (kind === "verification") {
    return (
      wireValue(payload, "state") === "passed_challenge" && wireValue(payload, "type") === "browser"
    );
  }

  return (
    kind === "settings" &&
    wireValue(payload, "state") === "success" &&
    wireValue(payload, "type") === "browser"
  );
}

function decodeReply(
  origin: string,
  operation: Exchange,
  status: number,
  payload: unknown,
): BrowserFlowResult {
  const { kind, body } = operation;

  if (status === redirectStatus) {
    if (isObject(payload)) {
      const path = browserFlowRedirect(origin, wireValue(payload, "redirect_browser_to"));
      if (path !== undefined) {
        return { kind: "redirect", path };
      }
    }
    return failed("invalid-flow");
  }

  if (
    body !== undefined &&
    status !== rejectedStatus &&
    isObject(payload) &&
    completed(kind, payload)
  ) {
    return { kind: "completed" };
  }

  const form = parseBrowserForm(origin, kind, payload, status === rejectedStatus);
  if (form !== undefined && (operation.flow === undefined || form.id === operation.flow)) {
    return { kind: "form", form };
  }
  return failed("invalid-flow");
}

async function exchange(context: ClientContext, operation: Exchange): Promise<BrowserFlowResult> {
  const { body, path, signal } = operation;
  const options = requestOptions(signal);
  if (body !== undefined) {
    options.headers.set("Content-Type", "application/json");
    options.method = "POST";
    options.body = body;
  }

  let response: Response;
  try {
    const { request } = context;
    response = await request(path, options);
  } catch {
    return failedExchange(signal, "unavailable");
  }

  if (!(response.ok || response.status === rejectedStatus || response.status === redirectStatus)) {
    return failed(failureCode(response.status));
  }

  const mime = jsonMediaType(response);
  if (mime !== "application/json") {
    return failed("invalid-flow");
  }

  try {
    const payload: unknown = await response.json();
    return decodeReply(context.origin, operation, response.status, payload);
  } catch {
    return failedExchange(signal, "invalid-flow");
  }
}

function failedExchange(
  signal: AbortSignal | undefined,
  code: BrowserFlowError,
): BrowserFlowResult {
  if (signal?.aborted === true) {
    return failed("canceled");
  }
  return failed(code);
}

function createBrowserFlowClient(origin: string, request: typeof fetch = fetch) {
  const context = { origin, request };

  return {
    start(kind: BrowserFlowKind, signal?: AbortSignal): Promise<BrowserFlowResult> {
      return exchange(context, { kind, path: `/auth/self-service/${kind}/browser`, signal });
    },
    read(kind: BrowserFlowKind, flow: unknown, signal?: AbortSignal): Promise<BrowserFlowResult> {
      const id = parseFlowId(flow);
      if (id === undefined) {
        return Promise.resolve(failed("invalid-flow"));
      }
      return exchange(context, {
        kind,
        path: `/auth/self-service/${kind}/flows?id=${id}`,
        signal,
        flow: id,
      });
    },
    submit(
      form: BrowserForm,
      input: BrowserSubmission,
      signal?: AbortSignal,
    ): Promise<BrowserFlowResult> {
      const id = parseFlowId(form.id);
      if (id === undefined) {
        return Promise.resolve(failed("invalid-flow"));
      }

      const action = browserFlowAction(origin, form.kind, id, origin + form.action);
      const fields = submissionBody(form.kind, input);
      if (action === undefined || fields === undefined) {
        return Promise.resolve(failed("invalid-flow"));
      }

      const body = JSON.stringify({ ...fields, [csrfKey]: form.csrf });
      return exchange(context, { kind: form.kind, path: action, signal, body, flow: id });
    },
  };
}

export type { BrowserFlowError, BrowserFlowResult, BrowserSubmission };
export { createBrowserFlowClient };
