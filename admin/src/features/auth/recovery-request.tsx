"use client";

import { type SubmitEvent, useCallback, useEffect, useRef, useState } from "react";
import { withAuthCookieLock } from "./auth-cookie-lock.ts";
import {
  type BrowserFlowResult,
  type BrowserSubmission,
  createBrowserFlowClient,
} from "./browser-flow.ts";
import type { BrowserForm } from "./browser-form.ts";

const labels = {
  email: "Email",
  submit: "Send recovery code",
  sent: "Check your email for a recovery code.",
  code: "Recovery code",
  redeem: "Verify code",
  password: "New password",
  save: "Save password",
  rejected: "The request was rejected. Check your input and try again.",
  loading: "Loading recovery form…",
  unavailable: "Password recovery is unavailable. Reload the page to try again.",
};

type RecoveryMode = "recovery" | "settings" | "verification";

async function requestRecovery(
  mode: RecoveryMode,
  signal: AbortSignal,
): Promise<BrowserFlowResult> {
  const client = createBrowserFlowClient(globalThis.location.origin);
  const flow = new URLSearchParams(globalThis.location.search).get("flow");
  if (flow !== null) {
    return client.read(mode, flow, signal);
  }

  return (
    (await withAuthCookieLock(() => client.start(mode, signal), signal)) ?? {
      kind: "error",
      code: "unavailable",
    }
  );
}

function updateRecovery(result: BrowserFlowResult, setResult: (reply: BrowserFlowResult) => void) {
  if (result.kind === "redirect") {
    globalThis.location.assign(result.path);
  } else if (result.kind === "completed") {
    globalThis.location.assign("/admin/");
  } else {
    setResult(result);
  }
}

function recoveryInput(form: BrowserForm, fields: FormData): BrowserSubmission | undefined {
  const code = fields.get("code");
  const email = fields.get("email");
  const password = fields.get("password");
  if (form.kind === "settings" && typeof password === "string") {
    return { kind: "settings", password };
  }
  if (typeof code === "string") {
    if (form.kind === "verification") {
      return { kind: "verification-code", code };
    }
    return { kind: "recovery-code", code };
  }
  if (typeof email === "string") {
    if (form.kind === "verification") {
      return { kind: "verification-email", email };
    }
    return { kind: "recovery-email", email };
  }
}

function RecoveryRequest(props: Readonly<{ mode: RecoveryMode }>) {
  const { mode } = props;
  const [result, setResult] = useState<BrowserFlowResult | null>(null);
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);

  useEffect(() => {
    const controller = new AbortController();
    requestRecovery(mode, controller.signal).then((reply) => {
      if (!controller.signal.aborted) {
        updateRecovery(reply, setResult);
      }
    });
    return () => controller.abort();
  }, [mode]);

  const submit = useCallback(
    (event: SubmitEvent<HTMLFormElement>): void => {
      event.preventDefault();
      if (result?.kind !== "form" || pending.current) {
        return;
      }

      const input = recoveryInput(result.form, new FormData(event.currentTarget));
      if (input === undefined) {
        return;
      }

      pending.current = true;
      setBusy(true);
      event.currentTarget.reset();
      const client = createBrowserFlowClient(globalThis.location.origin);
      const { form } = result;
      withAuthCookieLock(() => client.submit(form, input)).then((reply) => {
        updateRecovery(reply ?? { kind: "error", code: "unavailable" }, setResult);
        pending.current = false;
        setBusy(false);
      });
    },
    [result],
  );

  if (result === null) {
    return <output>{labels.loading}</output>;
  }
  if (result.kind !== "form") {
    return <output>{labels.unavailable}</output>;
  }

  return <RecoveryFields busy={busy} form={result.form} submit={submit} />;
}

const fieldDetails = {
  email: { label: labels.email, autocomplete: "email", submit: labels.submit, type: "email" },
  code: { label: labels.code, autocomplete: "one-time-code", submit: labels.redeem, type: "text" },
  password: {
    label: labels.password,
    autocomplete: "new-password",
    submit: labels.save,
    type: "password",
  },
};

function recoveryField(form: BrowserForm) {
  if (form.kind === "settings") {
    return form.fields.find((field) => field.name === "password");
  }

  return (
    form.fields.find((field) => field.name === "code") ??
    form.fields.find((field) => field.name === "email" && field.type !== "submit")
  );
}

type RecoveryFieldsProps = Readonly<{
  form: BrowserForm;
  busy: boolean;
  submit: (event: SubmitEvent<HTMLFormElement>) => void;
}>;

function RecoveryFields(props: RecoveryFieldsProps) {
  const field = recoveryField(props.form);
  if (!(field?.name === "email" || field?.name === "code" || field?.name === "password")) {
    return <output>{labels.unavailable}</output>;
  }

  const details = fieldDetails[field.name];
  const verification = props.form.kind === "verification";
  let fieldLabel = details.label;
  let buttonLabel = details.submit;
  if (verification && field.name === "email") {
    buttonLabel = "Send verification code";
  } else if (verification && field.name === "code") {
    fieldLabel = "Verification code";
  }

  return (
    <form data-slot="login-form" method="post" onSubmit={props.submit}>
      {props.form.rejected === true && <output>{labels.rejected}</output>}
      {field.name === "code" && !verification && <p>{labels.sent}</p>}
      <label>
        {fieldLabel}
        <input
          autoComplete={details.autocomplete}
          disabled={field.disabled}
          name={field.name}
          required={true}
          type={details.type}
        />
      </label>
      <button disabled={props.busy || field.disabled} type="submit">
        {buttonLabel}
      </button>
    </form>
  );
}

export { RecoveryRequest };
