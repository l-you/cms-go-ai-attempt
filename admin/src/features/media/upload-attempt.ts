import type { CreateMediaUploadInput } from "../../generated/graphql.ts";
import {
  declareUpload,
  finalizeUpload,
  type UploadAccepted,
  type UploadGrant,
  type UploadRejection,
} from "./upload-protocol.ts";

type UploadStage = "declaring" | "uploading" | "finalizing";
type UploadResult = UploadAccepted | UploadRejection | Readonly<{ kind: "unknown" }>;
const maximumUploadBytes = 20 * 1024 * 1024;
const acceptedTypes = ["image/png", "image/jpeg", "image/webp", "image/gif"] as const;

async function sendFile(file: File, grant: UploadGrant, signal: AbortSignal) {
  const headers = new Headers({ "Content-Type": grant.contentType });
  if (grant.checksumSha256 !== null) {
    headers.set("X-Amz-Checksum-Sha256", grant.checksumSha256);
  }
  const response = await fetch(grant.putUrl, {
    method: "PUT",
    headers,
    body: file,
    signal,
    credentials: "omit",
    redirect: "error",
    referrerPolicy: "no-referrer",
    cache: "no-store",
  });
  if (!response.ok) {
    throw new Error("File transfer unavailable");
  }
}

function createUploadAttempt(file: File, initialText: CreateMediaUploadInput["initialText"]) {
  if (
    file.size < 1 ||
    file.size > maximumUploadBytes ||
    !acceptedTypes.some((mime) => mime === file.type)
  ) {
    return null;
  }
  const input: CreateMediaUploadInput = {
    commandId: crypto.randomUUID(),
    filename: file.name,
    contentType: file.type,
    byteLength: file.size,
    initialText,
  };
  let grant: UploadGrant | null = null;
  let transferred = false;
  async function run(
    signal: AbortSignal,
    stage: (value: UploadStage) => void,
  ): Promise<UploadResult> {
    try {
      if (grant === null) {
        stage("declaring");
        const result = await declareUpload(input, signal);
        if (result.kind === "rejected") {
          return result;
        }
        grant = result;
      }
      if (!transferred) {
        stage("uploading");
        await sendFile(file, grant, signal);
        transferred = true;
      }
      stage("finalizing");
      return await finalizeUpload(input.commandId, grant.uploadId, signal);
    } catch {
      return { kind: "unknown" };
    }
  }
  return { run };
}

type UploadAttempt = NonNullable<ReturnType<typeof createUploadAttempt>>;

export type { UploadAttempt, UploadResult, UploadStage };
export { createUploadAttempt };
