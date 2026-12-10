---
name: proxy-header-duplication
description: httputil.ReverseProxy appends upstream response headers; a header the bff sets itself gets duplicated when the upstream sets it too
metadata:
  type: feedback
---

Pitfall: `httputil.ReverseProxy` copies upstream response headers into the client response with Add, not Set. If bff middleware sets a header (e.g. `X-Process-Id`) before the proxy runs and the upstream service also sends it, the client gets two lines.

**Why:** commit 11 live check showed `X-Process-Id` twice on bff responses. The coder called it acceptable; the doc presented it as normal output.

**How to apply:** when a header is set both by bff middleware and by an upstream service, check the proxied response for duplicates. Fix with `ModifyResponse` (delete the upstream copy) or do not set it on the bff side. Ask for a `curl -i` check of the proxied response, not only the direct service.
