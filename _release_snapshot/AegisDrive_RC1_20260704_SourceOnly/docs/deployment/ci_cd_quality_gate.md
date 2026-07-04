# CI/CD Quality Gate

Minimum gate:

- `python -m compileall packages apps scripts aegisdrive_testbench sitecustomize.py`
- C++ Gateway build
- `python -m aegisdrive_testbench run --suite gateway_http_contract --profile local`
- `python -m aegisdrive_testbench run --suite full_acceptance --profile local`
- `npm run build` in `apps/console-web`
- docker compose config checks
- source-only packaging
