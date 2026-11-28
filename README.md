# Optech (Go + React + TypeScript)

## Run it (one command, from this folder)

    go run .

Then open http://localhost:8080  (needs Go 1.22+; nothing else to install)

## Layout

    optech/
    ├── go.mod
    ├── backend/                 Go side
    ├── main.go                  entry point
    │   ├── app/                 models, store (stock/orders), handlers (API)
    │   └── web/                 serves the built React app (dist/)
    └── frontend/                React + TypeScript side (source)

## Changing the frontend (optional)

    cd frontend && npm install && npm run build

This rebuilds into backend/web/dist; then run the Go command again.
For live reload while editing: run the Go server, then `npm run dev` (http://localhost:5173).

## Orders, tracking and alerts

- Owner page: http://localhost:8080/admin  (username `dennis`, password `Dennis01`; override with ADMIN_USER / ADMIN_PASSWORD)
- Customers track an order on the shop page with order number + phone.
- Email alert to the owner on each new order (optional). Set before `go run .`:

  PowerShell:
    $env:SMTP_HOST="smtp.gmail.com"; $env:SMTP_PORT="587"
    $env:SMTP_USER="yourshop@gmail.com"; $env:SMTP_PASS="your-gmail-app-password"
    $env:ALERT_EMAIL="nangendodennis@gmail.com"   # where alerts go
    $env:ADMIN_PASSWORD="choose-a-strong-one"
    go run .

  Gmail needs 2-step verification on and an "App password" (not your normal password).
