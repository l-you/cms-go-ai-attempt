import type { CreateMediaUploadInput } from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { uuidV7 } from "../editor/post-list-url.ts";
import { mediaGraph } from "./media-graph.ts";

const create = /* GraphQL */ `
  mutation DeclareAdminMediaUpload($input: CreateMediaUploadInput!) {
    createMediaUpload(input: $input) {
      __typename
      ... on MediaUploadCreated { uploadId putUrl contentType checksumSha256 expiresAt }
      ... on MediaUploadRejected { code }
      ... on CommandConflict { conflictCode: code }
    }
  }
`;
const finalize = /* GraphQL */ `
  mutation FinalizeAdminMediaUpload($input: FinalizeMediaUploadInput!) {
    finalizeMediaUpload(input: $input) {
      __typename
      ... on MediaUploadFinalized { uploadId jobId }
      ... on MediaUploadRejected { code }
    }
  }
`;
const statusQuery = /* GraphQL */ `
  query ObserveAdminMediaUpload($uploadId: UUID!) {
    mediaUploadStatus(uploadId: $uploadId) { uploadId state expiresAt jobId mediaId }
  }
`;

const rejectionCodes = [
  "INVALID_INPUT",
  "UNAUTHENTICATED",
  "FORBIDDEN",
  "SCOPE_NOT_FOUND",
  "EXPIRED",
  "OBJECT_MISSING",
  "OBJECT_MISMATCH",
  "UNAVAILABLE",
  "COMMAND_CONFLICT",
] as const;
const uploadPhases = ["WAITING_FOR_UPLOAD", "VERIFYING", "READY", "FAILED", "EXPIRED"] as const;

type UploadRejection = Readonly<{ kind: "rejected"; code: (typeof rejectionCodes)[number] }>;
type UploadGrant = Readonly<{
  kind: "granted";
  uploadId: string;
  putUrl: string;
  contentType: string;
  checksumSha256: string | null;
}>;
type UploadAccepted = Readonly<{ kind: "accepted"; uploadId: string }>;
type UploadStatus = Readonly<{
  uploadId: string;
  state: (typeof uploadPhases)[number];
  mediaId: string | null;
}>;

function rejection(value: Record<string, unknown>): UploadRejection | null {
  const { __typename, code, conflictCode } = value;
  const candidate = __typename === "CommandConflict" ? conflictCode : code;
  const known = rejectionCodes.find((item) => item === candidate);
  if ((__typename === "MediaUploadRejected" || __typename === "CommandConflict") && known) {
    return { kind: "rejected", code: known };
  }
  return null;
}

function validPutUrl(value: string): boolean {
  try {
    const url = new URL(value);
    const local = url.hostname === "127.0.0.1" || url.hostname === "[::1]";
    return (
      url.username === "" &&
      url.password === "" &&
      url.hash === "" &&
      (url.protocol === "https:" || (url.protocol === "http:" && local))
    );
  } catch {
    return false;
  }
}

async function declareUpload(
  input: CreateMediaUploadInput,
  signal: AbortSignal,
): Promise<UploadGrant | UploadRejection> {
  const { createMediaUpload: value } = await mediaGraph(create, { input }, signal);
  if (isObject(value)) {
    const refused = rejection(value);
    if (refused !== null) {
      return refused;
    }
    const { __typename, uploadId, putUrl, contentType, checksumSha256, expiresAt } = value;
    if (
      __typename === "MediaUploadCreated" &&
      typeof uploadId === "string" &&
      uuidV7.test(uploadId) &&
      typeof putUrl === "string" &&
      validPutUrl(putUrl) &&
      contentType === input.contentType &&
      (checksumSha256 === null || typeof checksumSha256 === "string") &&
      typeof expiresAt === "string" &&
      Number.isFinite(Date.parse(expiresAt))
    ) {
      return { kind: "granted", uploadId, putUrl, contentType, checksumSha256 };
    }
  }
  throw new Error("Invalid upload grant");
}

async function finalizeUpload(
  commandId: string,
  uploadId: string,
  signal: AbortSignal,
): Promise<UploadAccepted | UploadRejection> {
  const { finalizeMediaUpload: value } = await mediaGraph(
    finalize,
    { input: { commandId } },
    signal,
  );
  if (isObject(value)) {
    const refused = rejection(value);
    if (refused !== null) {
      return refused;
    }
    const { __typename, uploadId: resultId, jobId } = value;
    if (
      __typename === "MediaUploadFinalized" &&
      resultId === uploadId &&
      typeof jobId === "string" &&
      uuidV7.test(jobId)
    ) {
      return { kind: "accepted", uploadId };
    }
  }
  throw new Error("Invalid upload finalization");
}

async function readUploadStatus(uploadId: string, signal: AbortSignal): Promise<UploadStatus> {
  const { mediaUploadStatus: value } = await mediaGraph(statusQuery, { uploadId }, signal);
  if (isObject(value)) {
    const { uploadId: resultId, state, mediaId } = value;
    const phase = uploadPhases.find((item) => item === state);
    if (
      resultId === uploadId &&
      phase !== undefined &&
      (mediaId === null || (typeof mediaId === "string" && uuidV7.test(mediaId))) &&
      (phase !== "READY" || mediaId !== null)
    ) {
      return { uploadId, state: phase, mediaId };
    }
  }
  throw new Error("Invalid upload status");
}

export type { UploadAccepted, UploadGrant, UploadRejection, UploadStatus };
export { declareUpload, finalizeUpload, readUploadStatus };
