# Public browser authentication gateway

- Read root CONSTRAINTS.md and docs/specs/api-auth.md before changing this boundary.
- Preserve exact method/path classification. Deny encoded/noncanonical paths before upstream I/O.
- At runtime, reject noncanonical paths before ServeMux can redirect/clean them.
- Keep upstream scheme/authority constructor-owned; no request value may select a destination.
- Q-006 is restricted to the documented exchange source line, never another HTTP call.
- Browser flow-init/logout GETs have effects. Keep HTTP/1, no connection reuse, no redirects/retries.
- Set actual read/write deadlines; context cancellation alone cannot interrupt an incoming body read.
- Admission precedes body allocation. No unbounded request wait queue or attacker-key map.
- Forward only exact session, continuity and public-URL-derived CSRF cookie names.
- Keep response validation atomic: no cookies, Location or body fragments before complete validation.
- Preserve cookie deletion/security semantics and public provider 4xx flow JSON.
- Origin/Host come from canonical configuration, never untrusted forwarded headers.
- Admin UI must independently validate JSON action/redirect/logout URLs before navigation/submission.
- Tests need actual HTTP deadline/cancellation/admission evidence and native Ory protocol integration.
- Do not claim native/browser/runtime/resource acceptance from the transport-only test suite.

- Peer quotas use only RemoteAddr; no live eviction/reset at capacity. Idle expiry follows full refill.
- Supply trusted monotonic time only; never accept quota timestamps or peer keys from request fields.
- Reject body-bearing requests with Connection: close so Go does not drain slow input before 429.
- Protected GraphQL session lookup needs its quota before private provider I/O when composed.
