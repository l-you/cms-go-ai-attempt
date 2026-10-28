# Identity service boundary

Ory owns credentials and sessions; CMS owns user mapping and authority. Never put role values in
editable identity traits or expose Ory Admin through the CMS public router.

Configuration defaults to loopback for both listeners, disabled registration, secure same-site
cookies and redacted logs. Deployment must explicitly bind the private network and replace the
example public/UI/SMTP URLs. Secrets and DSN are supplied at runtime, never committed. Private
Admin has no public route or host-port publication.

Use the checksum-pinned native tool for real local integration inside the existing Dev Container.
Do not start/rebuild containers. Disable Ory telemetry in the fixture/environment; do not use --dev
as proof of production cookie, CSRF or password behavior. Ory owns its upstream migrations in an
isolated database; Atlas owns CMS migrations. Production access and deployment need approval.
