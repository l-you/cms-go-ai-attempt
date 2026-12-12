"use client";

import { useQuery } from "@tanstack/react-query";
import { type SubmitEvent, useCallback, useSyncExternalStore } from "react";
import type { Locale } from "../../generated/graphql.ts";
import type { LocaleRegistry } from "../links/locale-registry.ts";
import type { DraftSelector } from "./post-draft.ts";
import { type PostPage, postListKey, readPostPage } from "./post-list.ts";
import { readPostListURL, writePostListURL } from "./post-list-url.ts";
import { PostRelationFilter } from "./post-relation-filter.tsx";

const pageSize = 20;

function subscribe(listener: () => void) {
  globalThis.addEventListener("popstate", listener);
  return () => globalThis.removeEventListener("popstate", listener);
}

function currentSearch() {
  return globalThis.location.search;
}

function serverSearch() {
  return "";
}

function navigate(params: URLSearchParams) {
  const url = new URL(globalThis.location.href);
  url.search = params.toString();
  if (url.href !== globalThis.location.href) {
    globalThis.history.pushState(null, "", url);
    globalThis.dispatchEvent(new Event("popstate"));
  }
}

type PanelProps = Readonly<{
  registry: LocaleRegistry;
  openDraft: (selector: DraftSelector) => Promise<void>;
  loading: boolean;
}>;

function PostListPanel({ registry, openDraft, loading }: PanelProps) {
  const search = useSyncExternalStore(subscribe, currentSearch, serverSearch);
  const enabled = registry.options.map(({ code }) => code);
  const { filter, after } = readPostListURL(
    new URLSearchParams(search),
    enabled,
    registry.defaultCode,
  );
  const page = useQuery({
    queryKey: [...postListKey, filter, after],
    queryFn: ({ signal }) => readPostPage({ filter, first: pageSize, after }, signal),
    retry: false,
  });

  const apply = useCallback(
    (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      const fields = new URLSearchParams();
      for (const [key, value] of new FormData(event.currentTarget)) {
        if (typeof value === "string") {
          fields.set(key, value);
        }
      }
      const codes = registry.options.map(({ code }) => code);
      const { filter: selected } = readPostListURL(fields, codes, registry.defaultCode);
      navigate(writePostListURL(new URLSearchParams(globalThis.location.search), selected));
    },
    [registry],
  );

  const next = useCallback(() => {
    const cursor = page.data?.endCursor;
    if (typeof cursor === "string") {
      navigate(writePostListURL(new URLSearchParams(globalThis.location.search), filter, cursor));
    }
  }, [filter, page.data]);

  const restart = useCallback(() => {
    navigate(writePostListURL(new URLSearchParams(globalThis.location.search), filter));
  }, [filter]);

  return (
    <section aria-label="Posts">
      <PostFilters key={search} apply={apply} filter={filter} registry={registry} />
      {page.isPending === true && <output>Loading posts…</output>}
      {page.isError === true && <output>Posts unavailable.</output>}
      {page.data !== undefined && (
        <PostRows
          entries={page.data.entries}
          locale={filter.locale}
          loading={loading}
          openDraft={openDraft}
        />
      )}
      {after !== undefined && (
        <button onClick={restart} type="button">
          First post page
        </button>
      )}
      {page.data?.hasNextPage === true && (
        <button onClick={next} type="button">
          Next post page
        </button>
      )}
    </section>
  );
}

function PostFilters({
  apply,
  filter,
  registry,
}: Readonly<{
  apply: (event: SubmitEvent<HTMLFormElement>) => void;
  filter: ReturnType<typeof readPostListURL>["filter"];
  registry: LocaleRegistry;
}>) {
  return (
    <form data-slot="post-form" onSubmit={apply}>
      <label>
        Search posts <input defaultValue={filter.search ?? ""} maxLength={100} name="postsSearch" />
      </label>
      <label>
        Filter posts by language
        <select defaultValue={filter.locale} name="postsLocale">
          {registry.options.map(({ code, displayName }) => (
            <option key={code} value={code}>
              {displayName}
            </option>
          ))}
        </select>
      </label>
      <label>
        Post kind
        <select defaultValue={filter.kind ?? ""} name="postsKind">
          <option value="">All kinds</option>
          <option value="SHORT">Short</option>
          <option value="LONG">Long</option>
        </select>
      </label>
      <label>
        Publication state
        <select defaultValue={filter.published?.toString() ?? ""} name="postsPublished">
          <option value="">Any state</option>
          <option value="true">Published</option>
          <option value="false">Unpublished</option>
        </select>
      </label>
      <PostRelationFilter kind="authors" locale={filter.locale} initial={filter.authorId ?? ""} />
      <PostRelationFilter kind="tags" locale={filter.locale} initial={filter.tagId ?? ""} />
      <button type="submit">Apply post filters</button>
    </form>
  );
}

type RowProps = Readonly<{
  entry: PostPage["entries"][number];
  locale: Locale;
  loading: boolean;
  openDraft: PanelProps["openDraft"];
}>;

function PostRow({ entry, locale, loading, openDraft }: RowProps) {
  const { id, title, slug, updatedAt, kind, published } = entry;
  const open = useCallback(async () => openDraft({ postId: id, locale }), [id, locale, openDraft]);
  return (
    <tr>
      <td>
        <button disabled={loading} onClick={open} type="button">
          {title || slug}
        </button>
      </td>
      <td>{kind}</td>
      <td>{published ? "Published" : "Unpublished"}</td>
      <td>
        <time dateTime={updatedAt}>{updatedAt}</time>
      </td>
    </tr>
  );
}

function PostRows(props: Readonly<Omit<RowProps, "entry"> & { entries: PostPage["entries"] }>) {
  if (props.entries.length === 0) {
    return <output>No matching posts.</output>;
  }
  return (
    <table>
      <thead>
        <tr>
          <th scope="col">Post</th>
          <th scope="col">Kind</th>
          <th scope="col">Publication</th>
          <th scope="col">Updated</th>
        </tr>
      </thead>
      <tbody>
        {props.entries.map((entry) => (
          <PostRow
            entry={entry}
            key={entry.id}
            locale={props.locale}
            loading={props.loading}
            openDraft={props.openDraft}
          />
        ))}
      </tbody>
    </table>
  );
}

export { PostListPanel };
