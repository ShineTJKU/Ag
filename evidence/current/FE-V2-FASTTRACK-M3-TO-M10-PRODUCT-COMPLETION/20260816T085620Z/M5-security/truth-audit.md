# M5 Truth Audit

- Security events remain events; no incident count is inferred.
- Risk metrics count backend-returned risk levels only.
- Failed metrics count backend-returned FAILED / FAIL / REVERTED results only.
- No threat score, map, containment, IOC, kill-session, or evidence-collection success is fabricated.
- The security page issues no mutation request.
- Fixture activation remains `import.meta.env.DEV && ?fixture=1` only.
