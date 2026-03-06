# System Architecture

## Runtime Composition
- Framework core: `humming-cms` runtime registry contracts.
- App layer: domain services and adapters.
- Delivery: Go HTTP API + static admin files.

## Replaceability
- Adapters isolate ORY, NATS, S3, DB, and GraphQL server concerns.
- Domain services depend on interfaces, not concrete integrations.
