# AGENTS.md

## Project purpose
- This repository is a Go rewrite of the upstream RevoTale CMS.
- The `cms/` directory is a git submodule pointing to `https://github.com/RevoTale/cms`.
- Treat `cms/` as the source reference for product behavior, data models, routes, content rules, redirects, and deployment assumptions.

## Working rules
- Be concise.
- Ask when requirements or reasoning are ambiguous.
- Do not assume missing details that affect architecture, data compatibility, or public behavior.
- Keep changes scoped to the request; avoid unrelated refactors.
- Do not edit files inside `cms/` unless the user explicitly asks to change the upstream source checkout.

## Rewrite guidance
- Before implementing a Go feature, inspect the matching implementation in `cms/` and preserve externally visible behavior unless a deliberate change is requested.
- Prefer clear Go code, the standard library, and stable, maintained packages.
- Model domain concepts explicitly instead of mirroring framework-specific Payload or Next.js structure when Go has a simpler shape.
- Keep compatibility notes near the ported code or in docs when behavior intentionally differs from `cms/`.
- Add focused tests for ported behavior, especially routes, validation, serialization, redirects, and permission-sensitive logic.

## Source CMS submodule
- Initialize with `git submodule update --init --recursive`.
- Check the pinned source revision with `git submodule status`.
- Update the source reference only when requested, using `git submodule update --remote cms`, then review upstream changes before porting.
- When reviewing changes, include `.gitmodules` and the `cms` gitlink if the submodule pointer changed.

## Expected checks
- For Go code, run `gofmt` on edited files.
- Run `go test ./...` when a Go module exists.
- Run `go vet ./...` for shared or behavior-sensitive changes when practical.
- If checks cannot run because the project is not scaffolded yet, say that clearly.
