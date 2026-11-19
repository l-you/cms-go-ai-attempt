# Native S3 fixture

RustFS1.0.5 is test infrastructure, not a production storage selection. Both archive
architectures are checksum-pinned; the check compares the extracted executable with
that archive before tests. Use root Task commands inside the CMS Dev Container.

Each test owns its process, ephemeral loopback port, temporary store and random signing
credentials. Disable the console, join the process before deleting its store, and keep
requests local. Never use real credentials, shared application buckets or production data.

Use AWS SDK v2 signing with explicit fixture credentials. Never load the default credential
chain. This package must not be imported by API or core production packages.
