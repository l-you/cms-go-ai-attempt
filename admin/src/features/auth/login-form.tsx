"use client";

import { type SubmitEvent, useCallback, useEffect, useRef, useState } from "react";
import { withAuthCookieLock } from "./auth-cookie-lock.ts";
import { type BrowserFlowResult, createBrowserFlowClient } from "./browser-flow.ts";
import type { BrowserForm } from "./browser-form.ts";

const labels = {
  identifier: "Email",
  password: "Password",
  submit: "Sign in",
  loading: "Loading sign-in form…",
  rejected: "The email or password was rejected.",
  unavailable: "Sign-in is unavailable. Reload the page to try again.",
};

function applyResult(result: BrowserFlowResult, setForm: (form: BrowserForm | null) => void) {
  switch (result.kind) {
    case "completed":
      globalThis.location.assign("/admin/");
      break;
    case "redirect":
      globalThis.location.assign(result.path);
      break;
    case "form":
      setForm(result.form);
      break;
    case "error":
      if (result.code !== "canceled") {
        setForm(null);
      }
      break;
    default:
      setForm(null);
  }
}

async function startLogin(signal: AbortSignal): Promise<BrowserFlowResult> {
  const client = createBrowserFlowClient(globalThis.location.origin);
  const flow = new URLSearchParams(globalThis.location.search).get("flow");
  if (flow === null) {
    return (
      (await withAuthCookieLock(() => client.start("login", signal), signal)) ?? {
        kind: "error",
        code: "unavailable",
      }
    );
  }

  return client.read("login", flow, signal);
}

function LoginForm() {
  const [form, setForm] = useState<BrowserForm | null>();
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);
  useEffect(() => {
    const controller = new AbortController();
    startLogin(controller.signal).then((reply) => {
      if (!controller.signal.aborted) {
        applyResult(reply, setForm);
      }
    });
    return () => controller.abort();
  }, []);

  const submit = useCallback(
    (event: SubmitEvent<HTMLFormElement>): void => {
      event.preventDefault();
      if (!form || pending.current) {
        return;
      }
      const fields = new FormData(event.currentTarget);
      const identifier = fields.get("identifier");
      const password = fields.get("password");
      if (typeof identifier !== "string" || typeof password !== "string") {
        return;
      }

      pending.current = true;
      setBusy(true);
      event.currentTarget.reset();
      const client = createBrowserFlowClient(globalThis.location.origin);
      withAuthCookieLock(() => client.submit(form, { kind: "login", identifier, password })).then(
        (reply) => {
          applyResult(reply ?? { kind: "error", code: "unavailable" }, setForm);
          pending.current = false;
          setBusy(false);
        },
      );
    },
    [form],
  );

  if (form === undefined) {
    return <output>{labels.loading}</output>;
  }

  return <LoginFields busy={busy} form={form} submit={submit} />;
}

function LoginFields(
  props: Readonly<{
    busy: boolean;
    form: BrowserForm | null;
    submit: (event: SubmitEvent<HTMLFormElement>) => void;
  }>,
) {
  const { busy, form, submit } = props;
  const identifier = form?.fields.find((field) => field.name === "identifier");
  const password = form?.fields.find((field) => field.name === "password");
  const method = form?.fields.find((field) => field.name === "method");
  if (!(identifier && password && method?.submitValue === "password")) {
    return <output>{labels.unavailable}</output>;
  }

  return (
    <form data-slot="login-form" method="post" onSubmit={submit}>
      {form?.rejected === true && <output>{labels.rejected}</output>}
      <label>
        {labels.identifier}
        <input
          autoComplete="username"
          disabled={identifier.disabled}
          name="identifier"
          required={identifier.required}
          type={identifier.type}
        />
      </label>
      <label>
        {labels.password}
        <input
          autoComplete="current-password"
          disabled={password.disabled}
          name="password"
          required={password.required}
          type="password"
        />
      </label>
      <button disabled={busy || method.disabled} type="submit">
        {labels.submit}
      </button>
    </form>
  );
}

export { LoginForm };
