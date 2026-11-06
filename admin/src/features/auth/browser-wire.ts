type BrowserRequest = RequestInit & { headers: Headers };

function requestOptions(signal: AbortSignal | undefined): BrowserRequest {
  const headers = new Headers();
  headers.set("Accept", "application/json");

  return {
    headers,
    cache: "no-store",
    credentials: "same-origin",
    redirect: "error",
    signal: signal ?? null,
  };
}

function jsonMediaType(response: Response): string | undefined {
  return response.headers.get("Content-Type")?.split(";")[0]?.trim().toLowerCase();
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function wireValue(object: Record<string, unknown>, key: string): unknown {
  return object[key];
}

export { isObject, jsonMediaType, requestOptions, wireValue };
