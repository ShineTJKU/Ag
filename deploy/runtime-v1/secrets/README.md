# Runtime V1 secrets

This directory holds the injected secrets for the runtime-v1 deployment.
Everything here is git-ignored. Generate the files with:

    deploy/runtime-v1/scripts/generate-secrets.ps1

Required files (each is a plain text file whose trimmed content is the secret):

| file                        | consumed as                          |
|-----------------------------|--------------------------------------|
| mysql_root_password         | mysql-v1 root password               |
| mysql_password              | mysql-v1 application user password   |
| jwt_secret                  | JWT_SECRET_FILE (cloud-api)          |
| minio_access_key            | MINIO_ACCESS_KEY_FILE (cloud-api)    |
| minio_secret_key            | MINIO_SECRET_KEY_FILE (cloud-api)    |
| anchor_signer_private_key   | ANCHOR_SIGNER_PRIVATE_KEY_FILE       |
| ota_key_wrap_secret         | OTA_KEY_WRAP_SECRET_FILE             |
| bootstrap_admin_password    | migration-runner (AEGIS_BOOTSTRAP_ADMIN_PASSWORD_FILE) |

Security rules (RUNTIME-CONFIG-01 §6):
- never commit these files (git-ignored)
- required secret missing/empty/insecure -> cloud-api startup FAIL
- evidence never contains secret values — only source identities
