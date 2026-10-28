# GraphQL generation

Pin gqlgen separately from runtime/tooling modules. The runtime and generator versions must
match and satisfy the seven-day release quarantine. Generate only schema-derived executable
and wire-model output; keep application policy and handwritten resolvers outside that output.
Do not let generation add CLI/tool dependencies to the root runtime module.
