# Private Ory identity adapter

Only worker/importer composition may import this package. Public API imports are forbidden by
the actual API dependency test. Never add an Admin origin to public API configuration/routes.
CMS owns roles; Ory wire traits contain email only. No passwords or credentials are accepted here.
Use bounded HTTP/1, no proxy environment, redirects or automatic retries. Durable application
dispatch/reconciliation governs effects. Real pinned native Ory tests remain mandatory.
