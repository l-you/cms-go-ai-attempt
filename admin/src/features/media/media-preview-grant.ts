import { isObject } from "../auth/browser-wire.ts";

type PreviewGrant = Readonly<{ url: string; expiresAt: number }>;
const loopbackIPv4 = /^127\.\d{1,3}\.\d{1,3}\.\d{1,3}$/u;

function safeImageUrl(value: string): boolean {
  try {
    const target = new URL(value);
    const local = loopbackIPv4.test(target.hostname) || target.hostname === "[::1]";
    return (
      (target.protocol === "https:" || (target.protocol === "http:" && local)) &&
      target.username === "" &&
      target.password === "" &&
      target.hash === ""
    );
  } catch {
    return false;
  }
}

function parsePreviewGrant(value: unknown, now: number): PreviewGrant | null {
  if (value === null) {
    return null;
  }
  if (isObject(value)) {
    const { url, expiresAt } = value;
    if (typeof url === "string" && typeof expiresAt === "string" && safeImageUrl(url)) {
      const deadline = Date.parse(expiresAt);
      if (Number.isSafeInteger(deadline) && deadline > now) {
        return { url, expiresAt: deadline };
      }
    }
  }
  throw new Error("Image grant is invalid or expired");
}

export type { PreviewGrant };
export { parsePreviewGrant };
