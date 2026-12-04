# Optech LS — payment and notification rollout

The Daraja, SMS and email integrations are implemented in the Go API. They remain disabled until the corresponding environment variables are configured in Render.

## 1. Required durable storage

M-Pesa checkout requires PostgreSQL because the Daraja callback must be matched to an order after the checkout request returns. Set `DATABASE_URL` on the Render web service before enabling M-Pesa.

The service initializes the PostgreSQL schema on startup. Existing JSON orders are **not** automatically imported; export/migrate them before switching production storage if they must be retained.

## 2. Safaricom Daraja (start in sandbox)

Create a Daraja app in the Safaricom developer portal and use its sandbox credentials first. Add these variables to Render:

- `MPESA_BASE_URL=https://sandbox.safaricom.co.ke`
- `MPESA_CONSUMER_KEY`
- `MPESA_CONSUMER_SECRET`
- `MPESA_SHORTCODE`
- `MPESA_PASSKEY`
- `MPESA_CALLBACK_URL=https://optech-api-29is.onrender.com/api/payments/mpesa/callback`

Use a callback URL reachable from the public internet. Configure the shortcode/passkey and transaction type to match the Daraja test product assigned to the app. Never commit credentials to Git.

After sandbox checkout succeeds, request/complete Safaricom production onboarding and replace the sandbox base URL and credentials with the production values. Do not accept real customer payments until production credentials and callbacks have been tested.

## 3. Africa's Talking SMS

Start with an Africa's Talking sandbox application and set:

- `AT_ENV=sandbox`
- `AT_USERNAME`
- `AT_API_KEY`

The app sends order-received, M-Pesa prompt, payment-confirmation, and order-status SMS. Configure a sender ID only if the provider account and destination country require/allow it. Switch to `AT_ENV=production` only after testing and account approval.

## 4. Email alerts

Set the SMTP credentials from your chosen mail provider:

- `SMTP_HOST`
- `SMTP_PORT=587` (or the provider's documented port)
- `SMTP_USER`
- `SMTP_PASS`
- `ALERT_EMAIL` (destination inbox for shop-owner alerts)

Use an app password or provider-issued SMTP credential, not your normal mailbox password.

## 5. Deployment order

1. Add the database connection and verify the service logs say PostgreSQL persistence is enabled.
2. Add Daraja sandbox credentials and verify logs say M-Pesa checkout is enabled.
3. Submit a sandbox order and verify the STK prompt, callback, receipt, and payment status.
4. Add Africa's Talking sandbox credentials and test SMS delivery.
5. Add SMTP credentials and test new-order and status-change email alerts.
6. Run the full storefront → checkout → admin → tracking regression tests.
7. Only then switch Daraja and SMS to production credentials.

## 6. Safety notes

- Never share API keys, passkeys, SMTP passwords, or database URLs in GitHub issues or source files.
- Use Render's Environment settings for secrets.
- Keep pay-on-delivery available while M-Pesa is disabled.
- Verify each M-Pesa callback against the stored checkout request, amount, customer phone, and receipt before marking an order paid.
- The service currently stores orders in local JSON when `DATABASE_URL` is absent. Render's local filesystem is not durable across all redeploy/restart scenarios.
