# Process composition

Commands read strict configuration once, establish process signals/JSON diagnostics, then invoke
the owning composition package. Do not put domain rules, SQL, or resolver policy in commands.

The API must not import Ory Admin, AI/social clients or worker composition. Database migrations
are an explicit release/operator command, never API startup. Production assets become a build
dependency with the first static-admin slice; the current P02 API is a read-only resource probe.

Only run binaries inside the existing cms-go Dev Container or an explicitly authorized deployment.
Never start/rebuild containers or access production implicitly while validating a command.
