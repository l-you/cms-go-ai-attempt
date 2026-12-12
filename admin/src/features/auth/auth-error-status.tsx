"use client";

import { useEffect, useState } from "react";
import { isObject, jsonMediaType, requestOptions, wireValue } from "./browser-wire.ts";
import { parseFlowId } from "./flow-targets.ts";

const loading = "Checking sign-in error…";
const failed = "The sign-in request could not be completed. Start again from the sign-in page.";
const unavailable = "Sign-in error details are unavailable. Start again from the sign-in page.";

async function readStatus(signal: AbortSignal): Promise<string> {
  const parameters = new URLSearchParams(globalThis.location.search);
  const id = parseFlowId(parameters.get("id"));
  if (id === undefined || parameters.size !== 1) {
    return unavailable;
  }

  try {
    const response = await fetch(`/auth/self-service/errors?id=${id}`, requestOptions(signal));
    if (!response.ok || jsonMediaType(response) !== "application/json") {
      return unavailable;
    }

    const payload: unknown = await response.json();
    if (
      isObject(payload) &&
      wireValue(payload, "id") === id &&
      isObject(wireValue(payload, "error"))
    ) {
      return failed;
    }
  } catch {
    return unavailable;
  }

  return unavailable;
}

function AuthErrorStatus() {
  const [status, setStatus] = useState(loading);

  useEffect(() => {
    const controller = new AbortController();
    readStatus(controller.signal).then((message) => {
      if (!controller.signal.aborted) {
        setStatus(message);
      }
    });
    return () => controller.abort();
  }, []);

  return <output>{status}</output>;
}

export { AuthErrorStatus };
