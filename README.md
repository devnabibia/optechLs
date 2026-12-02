# Optech — Svelte + Go eyewear shop

Optech is an eyewear storefront with a Svelte 5 + Vite frontend and a Go API. It includes product search and shape filters, a cart, checkout, order tracking and a protected owner dashboard.

## Requirements

- Go 1.22 or newer
- Node.js 20.19+ (or 22.12+) and npm

## Run locally

From the repository root, install and build the Svelte frontend first. The build output is embedded into the Go server.

```powershell
cd frontend
npm install
npm run build
cd ..
$env:ADMIN_USER="dennis"
$env:ADMIN_PASSWORD="use-a-long-unique-password"
go run .
```

Open http://localhost:8080. The owner dashboard is at http://localhost:8080/admin.

For frontend hot reload, run the Go server in one terminal and `npm run dev` in `frontend` in another. Vite proxies `/api` requests to Go on port 8080.

## Production configuration

Set these environment variables in your hosting provider's secret/environment settings:

- `PORT` — service port (defaults to 8080)
- `ADMIN_USER` — owner dashboard username (defaults to `dennis`)
- `ADMIN_PASSWORD` — required, strong unique password; the server refuses to start without it
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` — optional SMTP settings for order alerts
- `ALERT_EMAIL` — optional destination for order notifications

Never commit real credentials or app passwords. For Gmail SMTP, use a Google app password, not your account password.

## Project layout

```
backend/app/       Go models, store, handlers and email notifications
backend/web/       Go static-file embedder and owner dashboard
frontend/src/      Svelte components and styles
main.go            Go server entry point
```

## Build

```sh
cd frontend && npm install && npm run build
cd .. && go test ./... && go build ./...
```
