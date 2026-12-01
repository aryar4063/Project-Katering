# Deployment SnapDeploy + Aiven MySQL

## SnapDeploy
- Repository root: `/` (folder containing `go.mod` and `Dockerfile`).
- Branch: `main`.
- Dockerfile is included. The app listens on the platform-provided `PORT` (fallback `APP_PORT`, then `8080`).

## Runtime environment variables
Set these on the SnapDeploy container. Mark passwords and CA data as secrets.

- `DB_HOST`: Aiven MySQL hostname
- `DB_PORT`: Aiven MySQL port
- `DB_USER`: Aiven service username
- `DB_PASS`: Aiven service password
- `DB_NAME`: `katering_dapur_ibu`
- `DB_TLS_CA_B64`: base64 of the Aiven CA certificate PEM (recommended/required for CA verification)
- `APP_TIMEZONE`: `Asia/Jakarta`
- `COOKIE_SECURE`: `true`
- `SESSION_TTL_HOURS`: `8`
- `SESSION_IDLE_MINUTES`: `120`

Do not set `APP_PORT`; SnapDeploy supplies `PORT`.

## Aiven schema
Create a database named `katering_dapur_ibu` in Aiven if it does not exist. Run these files in order against that database:
1. `sql/001_auth_admin.sql`
2. `sql/002_katering.sql`

The SQL files use the hard-coded database name `katering_dapur_ibu`.

## Create the first admin
Run this on your own computer from the project directory, using the same Aiven connection variables (and `DB_TLS_CA_B64`) as the deployed app. The network access controls on Aiven must allow your current public IP for this one-time command.

PowerShell example:

```powershell
$env:DB_HOST = "AIVEN_HOST"
$env:DB_PORT = "AIVEN_PORT"
$env:DB_USER = "AIVEN_USER"
$env:DB_PASS = "AIVEN_PASSWORD"
$env:DB_NAME = "katering_dapur_ibu"
$env:DB_TLS_CA_B64 = "BASE64_CA_CERTIFICATE"
$env:ADMIN_PASSWORD = "CHOOSE_A_STRONG_PASSWORD"
go run ./cmd/createadmin -nama "Admin" -username admin -email admin@example.com
```

Do not commit `.env`, passwords, or database credentials to GitHub. Do not leave `ADMIN_PASSWORD` configured on the production web container.
