# Deploying Amal Jamaat

The server runs as three containers on one machine:

| Container | What it does |
|---|---|
| `caddy` | Takes HTTPS on ports 80 and 443, gets and renews the certificate from Let's Encrypt, compresses replies, and passes requests to the API. It keeps no access log. |
| `api` | The Go server (25 MB, distroless, non-root, read-only file system). It writes no request log and never sees a phone's IP address: Caddy strips the forwarding headers. |
| `db` | PostgreSQL 17. Reachable only from the API, never from outside. |

Run **one** `api` container. Rate limits and the settings cache live in its memory.

## What you need

- A Linux server with 1 CPU and 1 GB of memory or more. A small VPS is plenty for a few thousand people.
- Docker Engine 24+ with the Compose plugin (`docker compose version`).
- A domain name, for example `jamaat.example.org`, with an A (and AAAA, if the server has IPv6) record pointing at the server.
- Ports 80 and 443 open to the internet. Caddy needs port 80 for the certificate challenge.

## First install

```sh
# 1. Get the deployment files (the whole repository, or only deploy/).
sudo mkdir -p /opt/amal-jamaat && sudo chown "$USER" /opt/amal-jamaat
git clone https://github.com/ornixlabs-collab/amal-jamaat.git /opt/amal-jamaat
cd /opt/amal-jamaat/deploy

# 2. Settings.
cp .env.example .env
chmod 600 .env
openssl rand -base64 32          # paste as POSTGRES_PASSWORD in .env
# also set DOMAIN, ACME_EMAIL, and pin API_IMAGE to a version, e.g. :v1.0.0

# 3. The first Owner's key (prints 12 words and OWNER_PUBLIC_KEY=...).
docker run --rm --entrypoint /usr/local/bin/keygen ghcr.io/ornixlabs-collab/amal-jamaat:latest
#    Paste the OWNER_PUBLIC_KEY line into .env.
#    Write the 12 words on paper. They are the only way into the Owner account.

# 4. Start.
docker compose up -d --wait
curl -s https://jamaat.example.org/healthz    # {"data":{"ok":true,"version":"..."},"error":null}
```

The API applies database migrations by itself at every start, and makes the `OWNER_PUBLIC_KEY` account the first Owner while there is none.

If the image is private, sign in first: `docker login ghcr.io` with a GitHub token that can read packages. To build from this checkout instead of pulling, add `-f docker-compose.yml -f docker-compose.build.yml` to every `docker compose` command, plus `--build` on `up`.

## Connect the phone app

1. In the app's `.env`, set `JAMAAT_URL=https://jamaat.example.org`, then build the app.
2. On the Owner's phone, open **Jamaat**, then **Restore an earlier account**, and type the 12 words.
3. The **Ecosystem** row appears. From there, open the first group and make an invite code.

## Updates

With the CI/CD workflow, pushing a version tag (`git tag v1.0.1 && git push origin v1.0.1`) tests the code, publishes the image, and deploys it when the `DEPLOY_*` secrets are set (see below). By hand:

```sh
cd /opt/amal-jamaat/deploy
./backup.sh
sed -i 's|^API_IMAGE=.*|API_IMAGE=ghcr.io/ornixlabs-collab/amal-jamaat:v1.0.1|' .env
docker compose pull api && docker compose up -d --wait
```

To roll back, set the previous tag the same way and run `up` again. Migrations only add things, so an older API runs on a newer database.

## Backups

`backup.sh` writes a compressed `pg_dump` to `./backups` and keeps the last 14. Run it daily from cron, and copy the folder off the server (for example with `rclone` or `restic`):

```sh
crontab -e
30 3 * * * cd /opt/amal-jamaat/deploy && ./backup.sh >/dev/null
```

Restore into an empty database:

```sh
docker compose stop api
docker compose exec -T db psql -U jamaat -d postgres -c 'DROP DATABASE jamaat' -c 'CREATE DATABASE jamaat OWNER jamaat'
gunzip -c backups/jamaat-YYYYMMDDTHHMMSSZ.sql.gz | docker compose exec -T db psql -U jamaat -d jamaat
docker compose start api
```

The database holds group data and day reports only: no email, no name besides display names, no IP address. Still treat the backups as private.

## Health and logs

- `GET /healthz`: the process runs, and reports its version.
- `GET /readyz`: the database answers. Docker uses it as the API's health check.
- `docker compose ps`: every container should be `healthy`.
- `docker compose logs api`: start-up, migrations, the hourly cleanup counts and any error. No request is ever logged.

## CI/CD (GitHub Actions)

`.github/workflows/server.yml` runs on every push and pull request that touches the server:

1. **test**: `gofmt`, `go vet`, and every unit test with the race detector, against a real PostgreSQL.
2. **e2e**: builds the image and runs `deploy/e2e.sh`. That starts this exact stack (PostgreSQL, API, Caddy over HTTPS with a local certificate) and drives a whole journey: Owner sign-in, a group, an invite, a member joining, sync, reports, the view log, leaving.
3. **image** (main and version tags): builds for amd64 and arm64 and pushes to `ghcr.io/ornixlabs-collab/amal-jamaat` as `latest` (main), `vX.Y.Z` and `vX.Y` (tags), and the short commit hash.
4. **deploy** (version tags only): backs up, pulls the new tag and restarts over SSH. It needs these repository secrets (Settings → Secrets and variables → Actions), and runs in the `production` environment, so you can require an approval there:

| Secret | Value |
|---|---|
| `DEPLOY_HOST` | The server's address. Without it, the deploy step is skipped. |
| `DEPLOY_USER` | An SSH user in the `docker` group. |
| `DEPLOY_SSH_KEY` | A private key used only for deploys (`ssh-keygen -t ed25519`); add its public half to that user's `~/.ssh/authorized_keys`. |
| `DEPLOY_KNOWN_HOSTS` | The output of `ssh-keyscan your-server`. |
| `DEPLOY_DIR` | Optional. Defaults to `/opt/amal-jamaat/deploy`. |

## Running the end-to-end test yourself

```sh
./deploy/e2e.sh
# also drive the phone app's own Jamaat code against it:
APP_DIR=/path/to/amal-muhasabah PHP=php8.4 ./deploy/e2e.sh
```

It removes its containers and data when done.

## Security notes

- Only Caddy publishes ports. The database network has no route to the internet.
- The API container drops all Linux capabilities, can't gain privileges, and has a read-only file system.
- Keep `.env` at mode 600 and out of git: it holds the database password.
- Docker logs rotate (3 × 10 MB per container).
- Keep the host patched (`unattended-upgrades` on Debian or Ubuntu), and allow only SSH, 80 and 443 in the firewall.
