# Source security scan

Command:

```text
rg -n -i "jwt|private[_ -]?key|dangerouslySetInnerHTML|BEGIN (RSA|PRIVATE)|console\\.log" apps/console-web-v2/src
```

Result: `PASS` — exit code 1 with `no matches` (expected no-match result).

No JWT/private-key material, dangerous HTML injection, private-key blocks, or
console logging was found in V2 source. No secrets or environment files were
added.
