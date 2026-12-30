# Amal Jamaat

Server (and later the cross-platform app) for the Jamaat feature of Amal Muhasabah.

- `rules/day-rules.json`: the shared day-score and streak rules. The phone app, this server and the Flutter app all run every case.
- `server/`: the Go API.

Main rule: no traceability, zero tracking. Accounts are Ed25519 key pairs made on the device; the server keeps a public key under a random id, never an email, phone number, name or IP address.

## Server

```
cd server
go test ./...
```

Tests that need PostgreSQL skip unless `TEST_DATABASE_URL` is set. They wipe that database, so point it at a throwaway one and run packages one at a time:

```
docker run -d --rm --name jamaat-testdb -e POSTGRES_PASSWORD=test -e POSTGRES_DB=jamaat_test -p 127.0.0.1:55432:5432 postgres:17-alpine
TEST_DATABASE_URL="postgres://postgres:test@127.0.0.1:55432/jamaat_test?sslmode=disable" go test -p 1 ./...
```

## The first Owner

The platform needs one Owner before anyone else can be invited. Make the Owner's key without a phone:

```
cd server
go run ./cmd/keygen
```

It prints 12 recovery words and an `OWNER_PUBLIC_KEY=...` line. Set that variable on the server (with `DATABASE_URL`) and start it: the account becomes the first Owner, once. Then, on the Owner's phone, open the Jamaat tab, choose "Restore an earlier account" and type the 12 words. Nothing is saved or sent by `keygen`; keep the words private, they are the only way into the account.

## Deploying

`deploy/` holds the production stack (Docker Compose with PostgreSQL, the API image and Caddy for HTTPS), the backup script and an end-to-end test of the whole stack. `.github/workflows/server.yml` tests every change, publishes the image to GitHub Packages and can deploy version tags. Read [deploy/README.md](deploy/README.md) for the full guide.
