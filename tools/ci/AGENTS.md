# CI configuration tooling

This nested module pins the official Woodpecker CLI exclusively for offline configuration lint.
It must never become an API/runtime dependency. Use `task ci:check`; do not invoke local pipeline
execution because that starts containers and requires separate owner authorization.

Workflow commands call tools directly. Keep official images/native plugins digest-pinned and
record the registry inspection and real checks in the worklog. A valid configuration does not
prove that a remote CI run or repository merge protection has been configured.
