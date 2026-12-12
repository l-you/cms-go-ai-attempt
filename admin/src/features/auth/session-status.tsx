"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useCallback, useEffect, useRef, useState } from "react";
import type { SessionResult } from "./admin-session.ts";
import { withAuthCookieLock } from "./auth-cookie-lock.ts";
import { createCachedAdminSession } from "./cached-admin-session.ts";

type AdminSession = ReturnType<typeof createCachedAdminSession>;

const signIn = "Sign in";
const signOut = "Sign out";
const signingOut = "Signing out…";
const signOutFailed = "Could not sign out. Try again.";

function statusText(viewer: SessionResult): string {
  switch (viewer.kind) {
    case "authenticated":
      if (viewer.principal.role === "OWNER") {
        return "Signed in as owner";
      }
      return "Signed in as editor";
    case "anonymous":
      return "Signed out";
    case "unavailable":
      return "Session unavailable";
    default:
      return "Checking session…";
  }
}

function SessionStatus(props: Readonly<{ children: ReactNode }>) {
  const cache = useQueryClient();
  const session = useRef<AdminSession | null>(null);
  const [viewer, setViewer] = useState<SessionResult>({ kind: "canceled" });
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    const active = createCachedAdminSession(cache, globalThis.location.origin);
    session.current = active;
    function refresh() {
      active.refresh(controller.signal).then((result) => {
        if (!controller.signal.aborted && result.kind !== "superseded") {
          setViewer(result);
        }
      });
    }

    refresh();
    globalThis.addEventListener("focus", refresh);
    return () => {
      globalThis.removeEventListener("focus", refresh);
      controller.abort();
      session.current = null;
    };
  }, [cache]);

  const logout = useCallback(() => {
    const active = session.current;
    if (active === null || busy) {
      return;
    }

    setBusy(true);
    setFailed(false);
    withAuthCookieLock(() => active.logout()).then((result) => {
      if (session.current === active) {
        setBusy(false);
        setFailed(result === undefined || result.kind === "unavailable");
        if (result?.kind === "anonymous") {
          setViewer(result);
        }
      }
    });
  }, [busy]);

  let action: string = signOut;
  if (busy) {
    action = signingOut;
  }

  return (
    <>
      <output>{statusText(viewer)}</output>
      {viewer.kind === "anonymous" && (
        <p>
          <a href="/admin/login/">{signIn}</a>
        </p>
      )}
      {viewer.kind === "authenticated" && (
        <p>
          <button disabled={busy} onClick={logout} type="button">
            {action}
          </button>
        </p>
      )}
      {failed === true && <output>{signOutFailed}</output>}
      {viewer.kind === "authenticated" && (
        <div key={viewer.principal.id + viewer.principal.role}>{props.children}</div>
      )}
    </>
  );
}

export { SessionStatus };
