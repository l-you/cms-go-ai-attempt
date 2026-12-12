type SaveResult =
  | { kind: "saved"; revision: string }
  | { kind: "stale" | "rejected" | "unavailable" };
type SaveState = "idle" | "dirty" | "saving" | SaveResult["kind"];
type SaveDraft<Body> = (body: Body, revision: string, command: string) => Promise<SaveResult>;

type SaveOptions<Body> = Readonly<{
  save: SaveDraft<Body>;
  equal?: (left: Body, right: Body) => boolean;
  status: (state: SaveState) => void;
  newCommand: () => string;
}>;
const debounceMilliseconds = 3000;

class DraftAutosave<Body> {
  private body: Body;
  private confirmed: Body;
  private revision: string;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private command: { body: Body; id: string } | undefined;
  private readonly lifecycle = new AbortController();
  private phase: "ready" | "saving" | "stale" = "ready";

  private readonly options: SaveOptions<Body>;

  constructor(initial: Body, revision: string, options: SaveOptions<Body>) {
    this.options = options;
    this.body = initial;
    this.confirmed = initial;
    this.revision = revision;
  }

  edit(body: Body): void {
    if (this.equal(this.body, body)) {
      return;
    }
    this.body = body;
    if (
      this.phase === "stale" ||
      this.lifecycle.signal.aborted ||
      (this.command !== undefined && this.phase !== "saving")
    ) {
      return;
    }
    this.options.status("dirty");
    clearTimeout(this.timer);
    this.timer = setTimeout(() => {
      this.timer = undefined;
      return this.flush();
    }, debounceMilliseconds);
  }

  confirmedRevision(): string | null {
    return this.phase === "ready" &&
      this.command === undefined &&
      !this.lifecycle.signal.aborted &&
      this.equal(this.body, this.confirmed)
      ? this.revision
      : null;
  }

  async retry(): Promise<void> {
    if (this.command !== undefined) {
      await this.flush();
    }
  }

  dispose(): void {
    this.lifecycle.abort();
    clearTimeout(this.timer);
  }

  private equal(left: Body, right: Body): boolean {
    return (this.options.equal ?? Object.is)(left, right);
  }

  private async flush(): Promise<void> {
    if (this.phase !== "ready" || this.lifecycle.signal.aborted) {
      return;
    }
    if (this.command === undefined && this.equal(this.body, this.confirmed)) {
      this.options.status("idle");
      return;
    }
    const command = this.command ?? { body: this.body, id: this.options.newCommand() };
    this.command = command;
    this.phase = "saving";
    this.options.status("saving");
    const result = await this.options.save(command.body, this.revision, command.id);
    this.phase = "ready";
    if (this.lifecycle.signal.aborted) {
      return;
    }
    await this.finish(command.body, result);
  }

  private async finish(body: Body, result: SaveResult): Promise<void> {
    if (result.kind === "unavailable") {
      this.options.status(result.kind);
      clearTimeout(this.timer);
      this.timer = undefined;
      return;
    }
    this.command = undefined;
    if (result.kind !== "saved") {
      this.options.status(result.kind);
      if (result.kind === "stale") {
        this.phase = "stale";
      }
      return;
    }
    this.confirmed = body;
    this.revision = result.revision;
    this.options.status(this.equal(this.body, body) ? "saved" : "dirty");
    if (!this.equal(this.body, body) && this.timer === undefined) {
      await this.flush();
    }
  }
}

export type { SaveResult, SaveState };
export { DraftAutosave };
