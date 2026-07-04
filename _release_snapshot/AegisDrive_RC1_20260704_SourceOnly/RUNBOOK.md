# AegisDrive Runbook

Primary validation commands:

```bash
python -m compileall packages apps scripts
python -m aegisdrive_testbench run --suite full_acceptance
cd apps/console-web && npm install && npm run build
bash scripts/aegis-doctor.sh --profile ubuntu-vm
bash scripts/aegis-acceptance.sh --profile ubuntu-vm
bash scripts/aegis-package.sh
docker compose -f infra/docker/docker-compose.yml config
```
