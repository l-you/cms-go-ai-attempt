# Request authentication transport

Application AuthScope owns session coalescing and every role/capability decision.
This boundary only parses opaque credentials, uses the actual socket peer and applies shared
session quota once per operation before private authentication. Never trust forwarded headers.
Create scopes only after the canonical operation deadline exists. No stored context fields,
global credential/principal caches, provider URLs or token diagnostics.
Transport unit fixtures do not prove native Ory/PostgreSQL/API acceptance.
