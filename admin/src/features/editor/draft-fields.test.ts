import { expect, it } from "vitest";
import { draftFields, sameDraftFields } from "./post-draft.ts";

const imageId = "019bed23-1c20-7000-8000-000000000099";
const fields = {
  title: "A draft",
  markdown: "Body",
  slug: "a-draft",
  seoTitle: null,
  seoDescription: null,
  seoMediaId: null,
} as const;

it("retains the selected SEO media in the editable autosave snapshot", () => {
  const selected = { ...fields, seoMediaId: imageId };
  expect(draftFields(selected)).toEqual(selected);
});

it("treats changing or clearing SEO media as a real draft edit", () => {
  const selected = { ...fields, seoMediaId: imageId };
  expect(sameDraftFields(fields, { ...fields })).toBe(true);
  expect(sameDraftFields(fields, selected)).toBe(false);
  expect(sameDraftFields(selected, fields)).toBe(false);
});
