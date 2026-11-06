# Private credential import

Only the migration/import process can use this adapter. Keep it out of the API and identity
worker dependency graphs. Keep Ory Admin on the private network. Require HTTPS for credential
traffic except literal loopback used by native tests.

Accept only the validated migration credential type. Never log credential bytes, identity
traits, provider replies or DSNs. A create conflict or unconfirmed response must not overwrite
an identity. Resume belongs to the migration checkpoint, with stable external ID reconciliation.

Test changes against the pinned native Kratos binary and an owned Ory database. Prove that
a wrong password cannot trigger rehash and a correct legacy password persists the configured
replacement hash.
