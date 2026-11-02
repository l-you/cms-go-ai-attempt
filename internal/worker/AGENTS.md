# Private worker composition

Compose typed application ports and concrete adapters here; domain policy stays in application/core.
Never import worker composition or Ory Admin into the public API binary.
Use explicit worker configuration and a dedicated restricted database login. Startup validates
schema and capabilities read-only before polling or provider work; never repair grants or migrate.
Own two acquired idle connections until all supervised work has joined, then release/close.
Poll diagnostics are fixed numeric aggregate counters; never log private causes or payloads.
Process and signal acceptance uses the actual compiled binary/native provider in the Dev Container.
No Docker lifecycle or production access is implied by local native process tests.
