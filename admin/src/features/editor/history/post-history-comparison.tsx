import type { Snapshot } from "./post-history.ts";

function SnapshotFields({ snapshot }: Readonly<{ snapshot: Snapshot }>) {
  if (snapshot.shared !== null) {
    return (
      <dl>
        <dt>Author IDs</dt>
        <dd>{snapshot.shared.authorIds.join(", ")}</dd>
        <dt>Tag IDs</dt>
        <dd>{snapshot.shared.tagIds.join(", ") || "None"}</dd>
        <dt>Attachment ID</dt>
        <dd>{snapshot.shared.attachmentId ?? "None"}</dd>
      </dl>
    );
  }
  const localized = snapshot.localized;
  if (localized === null) {
    return null;
  }
  return (
    <>
      <dl>
        <dt>Title</dt>
        <dd>{localized.title || "None"}</dd>
        <dt>Slug</dt>
        <dd>{localized.slug}</dd>
        <dt>SEO title</dt>
        <dd>{localized.seoTitle ?? "None"}</dd>
        <dt>SEO description</dt>
        <dd>{localized.seoDescription ?? "None"}</dd>
        <dt>SEO media ID</dt>
        <dd>{localized.seoMediaId ?? "None"}</dd>
      </dl>
      <pre>{localized.markdown}</pre>
    </>
  );
}

function PostHistoryComparison({
  current,
  historical,
}: Readonly<{ current: Snapshot; historical: Snapshot }>) {
  return (
    <div data-slot="post-history-comparison">
      <section aria-label="Current draft snapshot">
        <h4>Current draft · {current.sequence}</h4>
        <SnapshotFields snapshot={current} />
      </section>
      <section aria-label="Historical snapshot">
        <h4>Historical revision · {historical.sequence}</h4>
        <SnapshotFields snapshot={historical} />
      </section>
    </div>
  );
}

export { PostHistoryComparison };
