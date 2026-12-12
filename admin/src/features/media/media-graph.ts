import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

async function mediaGraph(query: string, variables: object, signal?: AbortSignal) {
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");
  const reply = await fetch("/graphql", {
    ...options,
    method: "POST",
    body: JSON.stringify({ query, variables }),
  });
  const mime = jsonMediaType(reply);
  if (reply.ok && (mime === "application/json" || mime === "application/graphql-response+json")) {
    const payload: unknown = await reply.json();
    if (isObject(payload)) {
      const { data, errors } = payload;
      if (errors === undefined && isObject(data)) {
        return data;
      }
    }
  }
  throw new Error("Media request unavailable");
}

export { mediaGraph };
