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
