# Optech — Svelte + Go eyewear shop

Optech is an eyewear storefront with a Svelte 5 + Vite frontend and a Go API. It includes product search and shape filters, a cart, checkout, order tracking, a protected order dashboard and an owner catalogue manager for product creation, editing, stock updates and deletion.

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

Open http://localhost:8080. The owner dashboard is at http://localhost:8080/admin. Product and stock management is at http://localhost:8080/admin/products. Both require the admin credentials.

For frontend hot reload, run the Go server in one terminal and `npm run dev` in `frontend` in another. Vite proxies `/api` requests to Go on port 8080.

## Production configuration

Set these environment variables in your hosting provider's secret/environment settings:

- `PORT` — service port (defaults to 8080)
- `ADMIN_USER` — owner dashboard username (defaults to `dennis`)
- `ADMIN_PASSWORD` — required, strong unique password; the server refuses to start without it
- `DATABASE_URL` — PostgreSQL connection string; required for durable production orders, M-Pesa checkout and product catalogue management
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

## Owner catalogue management

The owner can add, edit and remove catalogue entries from `/admin/products`. Product writes require PostgreSQL (`DATABASE_URL`) so changes survive restarts and are shared with the storefront. A product referenced by a historical order cannot be deleted; edit its stock to zero instead. The admin API is protected by the same HTTP Basic Auth credentials as the orders dashboard.

## Payment and inventory safety

Order totals and stock deductions are calculated on the server. PostgreSQL checkout uses a transaction and row locks. M-Pesa callbacks are matched against the saved checkout request, amount, customer phone and receipt, and duplicate successful callbacks are idempotent. Paid orders cannot be cancelled through the normal status action because stock restoration without a refund would create an inventory/accounting mismatch.
