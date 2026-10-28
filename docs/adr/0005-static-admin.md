# ADR-0005: Static Next.js admin with reversible Markdown editing

Status: Accepted with the specification baseline `d22b1fe` on 2026-10-28.

## Context

The owner requires the existing visual language, strict TypeScript, shadcn, and Lexical while
keeping production free of a Node.js runtime.

## Decision

Build a Next.js static export served by the Go API. Fixed routes use query parameters for entity
IDs and locale. shadcn components consume shared semantic design tokens based on legacy styling.
GraphQL Code Generator types operations; native fetch and TanStack Query handle remote state.

Markdown is the canonical persisted representation. Lexical adapts the documented reversible
subset; raw Markdown remains available. Round-trip fixtures protect semantic content and stable
link tokens. Three-second autosave serializes writes and stops on revision conflict.

## Alternatives

- Payload runtime UI: couples the admin to the system being replaced.
- Next.js SSR/Server Actions: introduces the production server explicitly excluded by the owner.
- Persist Lexical JSON as canonical data: couples backend content to an editor-specific format.
- Copy generated CSS wholesale: makes visual ownership and future maintenance opaque.

## Consequences

Login/recovery flow UI uses Ory public endpoints. Authenticated state stays in memory and clears
on logout/principal change. Accessibility, keyboard flow, desktop/mobile rendering, and Markdown
round trips require real-browser evidence. Static output and CSP must be verified together.

## Contracts

[Admin](../specs/admin.md), [GraphQL/auth](../specs/api-auth.md), and
[constraints](../../CONSTRAINTS.md).
