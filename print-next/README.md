# Print Next

A small family web application for prioritizing 3D prints.
It uses one Go service, one SQLite database, and one shared password.

## Run locally

Use the mise-pinned Go and Node versions.
Set `HOUSEHOLD_PASSWORD` and `SESSION_KEY` in your shell without placing secrets in tracked files.
Generate a random session key with `openssl rand -hex 32`.

```sh
export DATABASE_PATH="$PWD/print-next.db"
go run ./cmd/print-next
```

Open <http://localhost:8080>.
The secure session cookie works on localhost; use HTTPS for other hosts.
You can set `LISTEN_ADDRESS` to change the bind address.
`THINGIVERSE_TOKEN` is optional: without it, only Thingiverse search is unavailable.

## Verify

```sh
go test -race ./...
go vet ./...
golangci-lint run
npm ci
npx playwright install chromium
npm run test:browser
go build ./cmd/print-next
```

Node and Playwright are test tools only.
The production image has no Node dependency.

To test the production image locally without deploying, use Podman and Python.
The smoke test creates and removes its own temporary container and volume.

```sh
podman build --network=host -t localhost/print-next:review .
python browser/smoke_image.py
```

The host-network option avoids the virtual network device requirement on this development host.

## Deploy on Fly.io

Run these commands from this directory.
The existing application is `3d-print-queue` in the `bitsmithy` organization, in Chicago (`ord`).
For that application, skip the application and volume creation commands below.
For a new installation, choose one application name and one region, and explicitly select the organization.
Update `app` and `primary_region` in `fly.toml` to match them.
Do not rely on Fly's default personal organization.

```sh
fly apps create <your-app-name> --org bitsmithy
fly volumes create print_data --region <your-region> --size 1
fly secrets set HOUSEHOLD_PASSWORD='<your-family-password>' SESSION_KEY='<your-random-session-key>'
fly secrets set THINGIVERSE_TOKEN='<your-token>'
fly deploy --ha=false
fly scale count 1
```

The Thingiverse secret command is optional.
Use your shell’s secret-safe input method if you do not want values saved in shell history.
Do not deploy multiple machines or regions: there is one SQLite writer and one persistent Fly Volume.
Startup initializes the database before the health endpoint becomes available.
The container gives the mounted volume to its unprivileged service user before starting Go.
Changing either the household password or session key invalidates existing sessions.

## Behavior and limits

The first queue entry prints next.
New models and requeued history records join at the end.
Requeue keeps the completed history record.
Remove offers a five-second Undo window before its request is saved; leaving the page during that window can leave the entry unchanged.

Search presents one mixed column of cards on phones and computers.
Only MakerWorld search cards have a source badge.
Each batch returns up to 12 results per source, taking models from MakerWorld, Printables, and Thingiverse in turn while preserving each source's relevance order.
One Show more action appends the next available pages without moving existing cards.
A failed page can be retried without skipping that page or repeating successful pages.
Source failures do not remove successful results, and a newer query cannot be replaced by late responses from an older search.
Printables and MakerWorld use undocumented interfaces and can change without notice.
MakerWorld search uses Bambu's cloud API without a Bambu account or API key.
Its website gateway can block server requests; the application does not use that gateway for search.
An external MakerWorld search link remains available when the cloud API is unavailable.
Thingiverse requires the App Token from its developer service, not the Client Secret.
Search requests identify the application as `PrintNext/1.0` instead of using Go's generic client identifier.
The application does not impersonate a browser or bypass anti-automation controls.

Queue cards open normal source links.
Bambu Handy handoff depends on the device and MakerWorld; arbitrary STL files are not sent to Bambu Handy.
The application does not download or store print files.

Family members manually refresh to see changes from another device.
There is no live synchronization or concurrent-edit handling.
The installable shell caches static offline assets only, not the family queue or history.
No queue mutations are saved offline.

The single-volume design has no custom backup or replication system.
Do not treat Fly volume snapshots as a guaranteed backup strategy.
