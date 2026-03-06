# AGENTS.md

## Engineering Rules
- use static sql and generators for the queries, avoid dynamic sql until needed.
- for the nested loops with conditions extract the logic to the sepratae function.
- Keep modules namespaced and replaceable behind interfaces.
- Route framework/runtime concerns through `humming-cms` contracts.

## Testing Rules
- Use `testify` (`assert`, `require`, `suite`, `mock`) for all tests.
