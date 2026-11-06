import {
  type Principal,
  readViewer,
  revokeBrowserSession,
  type ViewerState,
} from "./session-wire.ts";

type SessionResult = ViewerState | Readonly<{ kind: "superseded" }>;

function samePrincipal(previous: Principal | null, next: Principal): boolean {
  return previous?.id === next.id && previous.role === next.role;
}

function createAdminSession(origin: string, clearCache: () => void, request: typeof fetch = fetch) {
  let current: Principal | null = null;
  let issued = 0;
  let supersededThrough = 0;
  let loggingOut = false;

  function clearSession(): void {
    current = null;
    clearCache();
  }

  return {
    async refresh(signal?: AbortSignal): Promise<SessionResult> {
      if (loggingOut) {
        return { kind: "superseded" };
      }

      issued += 1;
      const started = issued;
      const state = await readViewer(request, signal);
      if (started <= supersededThrough) {
        return { kind: "superseded" };
      }

      if (signal?.aborted === true) {
        return { kind: "canceled" };
      }

      if (state.kind === "anonymous") {
        supersededThrough = started;
        clearSession();
      } else if (state.kind === "authenticated") {
        supersededThrough = started;
        if (!samePrincipal(current, state.principal)) {
          current = state.principal;
          clearCache();
        }
      }
      return state;
    },

    async logout(signal?: AbortSignal): Promise<SessionResult> {
      if (loggingOut) {
        return { kind: "superseded" };
      }

      if (signal?.aborted === true) {
        return { kind: "canceled" };
      }

      loggingOut = true;
      supersededThrough = issued;
      try {
        const kind = await revokeBrowserSession(origin, request, signal);
        if (kind === "anonymous") {
          clearSession();
        }
        return { kind };
      } finally {
        loggingOut = false;
      }
    },
  };
}

export type { SessionResult };
export { createAdminSession };
