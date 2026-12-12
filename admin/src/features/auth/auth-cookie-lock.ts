const cookieLock = "revotale-cms-ory-cookies";

async function withAuthCookieLock<T>(
  operation: () => Promise<T>,
  signal?: AbortSignal,
): Promise<T | undefined> {
  const { locks } = globalThis.navigator;
  if (locks === undefined || signal?.aborted === true) {
    return undefined;
  }

  try {
    if (signal === undefined) {
      return await locks.request(cookieLock, operation);
    }
    return await locks.request(cookieLock, { signal }, operation);
  } catch {
    return undefined;
  }
}

export { withAuthCookieLock };
