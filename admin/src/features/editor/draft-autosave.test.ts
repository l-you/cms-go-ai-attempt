import { expect, it, vi } from "vitest";
import { DraftAutosave, type SaveResult } from "./draft-autosave.ts";

it("debounces edits, serializes saves and halts on stale revision", async () => {
  vi.useFakeTimers();
  try {
    const first = Promise.withResolvers<SaveResult>();
    const save = vi.fn<(body: string, revision: string, command: string) => Promise<SaveResult>>();
    save.mockReturnValueOnce(first.promise).mockResolvedValueOnce({ kind: "stale" });
    const status = vi.fn();
    const editor = new DraftAutosave<string>("initial", "r1", {
      save,
      status,
      newCommand: () => "command",
    });
    expect(editor.confirmedRevision()).toBe("r1");
    editor.edit("first");
    expect(editor.confirmedRevision()).toBeNull();
    await vi.advanceTimersByTimeAsync(2000);
    editor.edit("latest");
    await vi.advanceTimersByTimeAsync(2999);
    expect(save).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);
    expect(save).toHaveBeenCalledWith("latest", "r1", "command");
    editor.edit("queued");
    await vi.advanceTimersByTimeAsync(3000);
    expect(save).toHaveBeenCalledTimes(1);
    first.resolve({ kind: "saved", revision: "r2" });
    await vi.advanceTimersByTimeAsync(0);
    expect(save).toHaveBeenLastCalledWith("queued", "r2", "command");
    expect(editor.confirmedRevision()).toBeNull();
    editor.edit("retained");
    await vi.advanceTimersByTimeAsync(3000);
    expect(save).toHaveBeenCalledTimes(2);
    expect(status).toHaveBeenLastCalledWith("stale");
    expect(editor.confirmedRevision()).toBeNull();
    editor.dispose();
  } finally {
    vi.useRealTimers();
  }
});

it("retries an ambiguous save with the original command before sending newer edits", async () => {
  vi.useFakeTimers();
  try {
    const save = vi.fn<(body: string, revision: string, command: string) => Promise<SaveResult>>();
    save.mockResolvedValueOnce({ kind: "unavailable" });
    save.mockResolvedValueOnce({ kind: "saved", revision: "r2" });
    save.mockResolvedValueOnce({ kind: "saved", revision: "r3" });
    const newCommand = vi
      .fn<() => string>()
      .mockReturnValueOnce("first")
      .mockReturnValueOnce("next");
    const editor = new DraftAutosave<string>("initial", "r1", {
      save,
      status: vi.fn(),
      newCommand,
    });
    editor.edit("in flight");
    await vi.runOnlyPendingTimersAsync();
    expect(editor.confirmedRevision()).toBeNull();
    editor.edit("newer edit");
    await vi.runOnlyPendingTimersAsync();
    expect(save).toHaveBeenCalledTimes(1);
    await editor.retry();
    expect(save.mock.calls).toEqual([
      ["in flight", "r1", "first"],
      ["in flight", "r1", "first"],
      ["newer edit", "r2", "next"],
    ]);
    expect(editor.confirmedRevision()).toBe("r3");
    editor.dispose();
  } finally {
    vi.useRealTimers();
  }
});
