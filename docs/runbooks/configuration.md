# API configuration

The parser is implemented; the API composition root is the next P02 slice. These settings do not
start a server yet. Configuration is read once from an explicit process environment snapshot.
Unknown `CMS_` keys and duplicate owned keys fail closed. Unrelated OS/tool variables are ignored.
There is no implicit environment mode, `.env` loader or migration-on-start behavior.

| Key | Required/default | Validation |
| --- | --- | --- |
| `CMS_ENV` | required | `production`, `development`, `test` |
| `CMS_LISTEN` | required | literal IP and port, or `:port`; port 1–65535 |
| `CMS_DATABASE_URL` | direct or file | PostgreSQL URL with host and database; no fragment |
| `CMS_DATABASE_URL_FILE` | direct or file | mounted secret, at most 4096 bytes |
| `CMS_ALLOWED_ORIGINS` | required | comma-separated exact origins; HTTPS in production |
| `CMS_DB_MAX_CONNS` | 4 | 1–20; fixed small pool for memory feasibility |
| `CMS_GRAPHQL_BODY_BYTES` | 262144 | 1–1048576 |
| `CMS_GRAPHQL_DEPTH` | 12 | 1–32 |
| `CMS_GRAPHQL_ALIASES` | 20 | 1–100 |
| `CMS_GRAPHQL_ROOT_FIELDS` | 20 | 1–100 |
| `CMS_GRAPHQL_COMPLEXITY` | 600 | 1–2000 |
| `CMS_GRAPHQL_VARIABLE_DEPTH` | 20 | 1–32 |
| `CMS_READ_TIMEOUT` | `10s` | positive Go duration, at most `30s` |
| `CMS_WRITE_TIMEOUT` | `15s` | positive Go duration, at most `30s` |

Origins have no path, trailing slash, query, fragment, credentials or wildcard. Development/test
may use HTTP for local browser tests. Direct and file database secrets cannot both be nonempty.
Mounted files are opened relative to their parent with `os.OpenInRoot`; symlinks cannot escape
that parent. File errors omit the path, URL and underlying error. Formatting secret wrappers
redacts their values, including Go-syntax configuration dumps. Never log `Secret.Value()`.

The configurable ceilings prevent accidentally unbounded memory/query work; approved production
defaults remain those in the API specification. Higher configurations still must pass the same
16 MiB process peak gate and must not be treated as performance evidence by themselves.

Development PostgreSQL connection variables supplied by the container are tooling inputs.
Pass the database reference explicitly as `CMS_DATABASE_URL` when composing the API. The API never
silently falls back to a tooling `DATABASE_URL`. Do not paste resolved credentials into commands,
logs, screenshots or reports.

What: explicit validated composition-root settings and bounded secret-file loading.
Why: fail startup on typos/unsafe origins while keeping credentials out of error reporting.
