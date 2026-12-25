# sm2hub

[![Release](https://img.shields.io/github/v/release/VGottselig/sm2hub?sort=semver)](https://github.com/VGottselig/sm2hub/releases/latest)
[![Docker Hub](https://img.shields.io/docker/pulls/gottselig/sm2hub?logo=docker&label=docker%20pulls)](https://hub.docker.com/r/gottselig/sm2hub)
[![Tests](https://github.com/VGottselig/sm2hub/actions/workflows/release.yml/badge.svg)](https://github.com/VGottselig/sm2hub/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**Send G-code from any slicer to your Snapmaker over WiFi and start the print right away — no
tapping on the touchscreen.** sm2hub poses as an OctoPrint server, so OrcaSlicer,
PrusaSlicer, SuperSlicer and Cura can use it as a printer. A small web GUI shows the log, your
uploads and, if you run [Spoolman](https://github.com/Donkie/Spoolman), books the filament each
print used. Spoolman is optional, everything else works without it.

![The web GUI: upload table with filament bookings, filament stock and upload form](docs/screenshots/gui.png)

| Printer | Upload | Start the print | Laser / CNC module check |
|---|---|---|---|
| Snapmaker 2.0 (A150 / A250 / A350) | ✓ | ✓ | ✓ |
| J1, Artisan, U1 | ✓ | on the touchscreen | – |

Developed and used daily with an A350; J1, Artisan and U1 rely on upstream's code and are not
tested here. Runs as a Docker container (amd64, arm64, Raspberry Pi) or as a single binary on
Linux, macOS and Windows.

> sm2hub is a fork of [macdylan/sm2uploader](https://github.com/macdylan/sm2uploader) (upstream 3.3);
> up to 4.0.0 it was called sm2uploader too. "sm2" stands for Snapmaker 2.0.
> The command-line uploader, discovery and SMFix are upstream's work; the web GUI, print start,
> Spoolman bookings and laser/CNC handling were added here. See the [changelog](CHANGELOG.md).

## Features

- **Print from the slicer** — (Snapmaker 2.0) *Print* in the slicer uploads and starts the job with the same
  sequence as Snapmaker Luban (heating included), then checks that the printer really loaded it.
- **Authorize once** — the touchscreen *Allow* is needed a single time; the token is kept across
  restarts and never thrown away when the printer is just busy.
- **Web GUI** — upload form, live log, progress bar and a table of the last uploads with *Print
  again*, all refreshing by themselves. No build step, no external assets.
- **Upload now, print later** — a plain *Upload* is kept on sm2hub and printed from the table
  when you are ready (the Snapmaker does not keep files sent over WiFi anyway).
- **Spoolman bookings** (optional) — filament used per tool is read from the G-code and booked when
  the print starts; correct or cancel per row, missing spools are created automatically, and the
  stock is shown as colour chips.
- **Laser and CNC** — jobs are recognized, sent as `.nc` / `.cnc` with the right type, and refused
  before sending if the wrong module is mounted.
- **Found automatically** — announces itself as OctoPrint via mDNS, so slicers and Home Assistant
  discover it; finds the printer itself by UDP broadcast like Luban.
- **Multi-extruder optimizations** (upstream SMFix) — smart preheat on tool changes, shutting off
  nozzles that are no longer needed.

## Quick start (Docker)

Save as `docker-compose.yml`, set the printer's IP (or hostname) and start it with
`docker compose up -d`:

```yaml
services:
  sm2hub:
    image: gottselig/sm2hub:latest
    container_name: sm2hub
    restart: unless-stopped
    command: ["-host", "192.168.1.50"]   # your Snapmaker
    environment:
      TZ: Europe/Berlin                  # timestamps in the GUI
    ports:
      - "8844:8844"                      # web GUI + OctoPrint API
    volumes:
      - sm2_data:/data                   # token, upload table, G-code copies – keep it

volumes:
  sm2_data:
```

1. Open `http://<docker-host>:8844` — the GUI shows the log.
2. Send the first job (from the slicer or the GUI upload form). The printer asks once on the
   touchscreen whether to **Allow** the connection — confirm it. From then on it stays silent.
3. Update with `docker compose pull && docker compose up -d`; the token survives in `/data`.

To be discovered via mDNS, set `MDNS_NAME: sm2hub (A350)` and use `network_mode: host` instead of
`ports:` (multicast has to reach the LAN).

### With Spoolman (optional)

Without `SPOOLMAN_URL` uploads are only listed and nothing is booked. To book filament, add the
URL of your Spoolman, or run both together:

```yaml
services:
  sm2hub:
    image: gottselig/sm2hub:latest
    container_name: sm2hub
    restart: unless-stopped
    command: ["-host", "192.168.1.50"]   # your Snapmaker
    environment:
      TZ: Europe/Berlin
      SPOOLMAN_URL: http://spoolman:8000 # switches the filament bookings on
    ports:
      - "8844:8844"
    volumes:
      - sm2_data:/data

  spoolman:
    image: ghcr.io/donkie/spoolman:latest
    container_name: spoolman
    restart: unless-stopped
    environment:
      TZ: Europe/Berlin
    ports:
      - "7912:8000"                      # Spoolman's own web GUI
    volumes:
      - spoolman_data:/home/app/.local/share/spoolman

volumes:
  sm2_data:
  spoolman_data:
```

Spoolman's own GUI is at `http://<docker-host>:7912`. You do not have to enter anything there first:
missing spools are created from the G-code. If sm2hub runs with `network_mode: host`, it reaches
Spoolman through the published port: `SPOOLMAN_URL: http://127.0.0.1:7912`.

## Screenshots

| | |
|---|---|
| **Upload in progress** | ![Progress bar of a running upload](docs/screenshots/progress.png) |
| **Print again, change filament, delete** | ![Menu of an upload row](docs/screenshots/menu.png) |
| **Laser and CNC jobs have their own tabs** | ![Laser tab](docs/screenshots/laser.png) |

The jobs shown are demo data.

## Setting up the slicer

Add a *physical printer* / *network printer* of type **OctoPrint**:

| Slicer | Where | Host / URL |
|---|---|---|
| OrcaSlicer, Snapmaker Orca | printer → *Connection* (Wi-Fi icon) → Host type *OctoPrint* | `http://<docker-host>:8844` |
| PrusaSlicer, SuperSlicer | *Physical printer* → *OctoPrint* | `http://<docker-host>:8844` |
| Cura | *OctoPrint Connection* plugin → add manually | `http://<docker-host>:8844` |

The API key can stay empty or be anything; *Test* should report success. Then
**Print** = upload and start, **Upload** = keep on sm2hub for later.

## Binaries

Prefer a plain program over Docker? Download the zip for your system from the
[latest release](https://github.com/VGottselig/sm2hub/releases/latest)
(Linux amd64 / arm6 / arm7, macOS Intel / Apple Silicon, Windows 32 / 64 bit).

```bash
# OctoPrint server + web GUI (CTRL-C to stop)
./sm2hub -octoprint :8844 -host 192.168.1.50

# one-off upload from the command line, the printer is discovered
./sm2hub /path/to/model.gcode
```

On **Windows** double-click `start-octoprint.bat`, enter a port, and keep the window open while
you print. On **macOS** a downloaded binary is blocked at first — allow it with
`xattr -d com.apple.quarantine sm2hub-darwin-*`.

<details>
<summary>Command-line examples (upstream)</summary>

```bash
## Discover mode
$ sm2hub /path/to/code-file1 /path/to/code-file2
Discovering ...
Use the arrow keys to navigate: ↓ ↑ → ←
? Found 3 machines:
  ▸ A350-3DP@192.168.1.20 - Snapmaker A350
    A250-CNC@192.168.1.18 - Snapmaker A250
    J1V19@192.168.1.19 - Snapmaker-J1
Printer IP: 192.168.1.19
Printer Model: Snapmaker J1
Uploading file 'code-file1' [1.2 MB]...
  - SACP sending 100%
Upload finished.

## Use printer id (from knownhosts)
$ sm2hub -host J1V19 /path/to/code-file1

## If UDP discovery does not work, give the IP
$ sm2hub -host 192.168.1.20 /file.gcode
```

`sm2hub -h` lists all options. A [Chinese readme](README.zh-cn.md) of the upstream
command-line tool is available as well.

</details>

---

## How it works

All of this hangs off the OctoPrint server (`-octoprint`); the plain command-line upload is
unchanged from upstream.

### Web GUI

Open the OctoPrint address in a browser (e.g. `http://localhost:8844`) and you get more than the
slicer endpoint:

- an **upload form** (below the filament stock) with an optional *Start print immediately* checkbox
- the **recent log**, colour-coded, refreshing itself every 3 s — no manual reload
- the **upload table** described below, refreshing every 5 s

The page is a single self-contained HTML string with inline CSS, no external assets and no build
step. It has **no authentication**: keep the port on a trusted LAN. Everything that changes state
is a POST, so no link and no browser prefetch can trigger it.

### Start prints after upload

This works on the Snapmaker 2.0 only. On J1, Artisan and U1 the file is uploaded, the log says so,
and the print is started on the touchscreen; nothing is booked until you press *Book*.

`-start` (or `START=true`, or `print=true` from the slicer, or the GUI checkbox) uploads via
`/prepare_print` and then calls `/start_print` — the same sequence Snapmaker Luban uses, so the
heating sequence runs and the file becomes the active job. Afterwards `/status` is polled to confirm
the printer really loaded that file; if it reports a different one, the upload is reported as failed
instead of a false "Upload finished".

### Upload without start: kept on sm2hub only

A slicer *Upload* without `print=true` (or the GUI without the checkbox) does **not** go to the
printer — the Snapmaker does not keep files sent over WiFi anyway. The file is stored next to the
ledger and gets open rows at 0 g, marked **only sm2**. *Print* in the row's ⋯ menu sends it later,
starts it and books those same rows.

An Upload+Start that never got the file onto the printer (offline, busy, touchscreen authorization
timed out) ends up exactly the same way, with the reason as a ⚠ on the tag. The slicer still gets
HTTP 200, otherwise it throws the export away. Nothing is retried automatically.

The ⋯ menu of a row also holds *Upload to printer* (sent, not started — handy for laser and CNC
jobs you start at the machine), *Print again*, *Change filament …* (refund on the old spool, the
same grams on the new one) and *Delete* (removes the upload and its copy from the table; Spoolman
bookings stay untouched — cancel first to refund).

### Laser and CNC jobs

The job kind comes from the Luban header (`;header_type: laser|cnc|3dp`), otherwise from the
extension (`.nc` = laser, `.cnc` = CNC, everything else = 3D print). Laser and CNC jobs are sent
with their `type` and under the name the printer expects (`.nc` / `.cnc`, also when the slicer
named them `.gcode`), never pass through SMFix and never book filament. Before sending, the mounted
module is checked: a laser job with the 3D print head on is refused, the file stays on sm2hub.
The upload table has one tab per kind.

### Discovery via mDNS

With `-mdns "<name>"` sm2hub announces itself as OctoPrint (`_octoprint._tcp`) with `path`,
`api`, a stable `uuid` and `model=sm2uploader` in the TXT record, so slicers and Home Assistant
list it without typing an address. In Docker this needs `network_mode: host`; only LAN interfaces
are announced (no Docker bridges or VPN tunnels).

### Token persistence

The printer token is written to `knownhosts` as soon as it is (re)obtained, not only on a clean
shutdown, so it survives an unclean restart and does not force a fresh touchscreen authorization.
A `403` from `/connect` is treated as *printer busy* (another client holds the printer's single
connection) and keeps the valid token instead of discarding it. Waiting for the touchscreen is
capped at 5 minutes so the printer is never blocked indefinitely.

### Filament bookings to Spoolman

Every upload is parsed for its filament consumption and recorded; when a print is actually started,
the consumption is booked to Spoolman right away.

```
Time         | File                             | Filament                 | G-code g | booked g | remaining g | Print time | Cost   | Action
30 Jul 12:53 | ElefantMobile_0.2mm_4h25m.gcode  | ■ DEEPLEE PLA PRO Rosa   |       46 |     [46] |         954 | 4h 24m 54s | 0.63 € | Book · Set · Cancel
```

One row per (upload × filament slot), newest first. The amount appears **twice on purpose**: on the
left the immutable value from the G-code, on the right what Spoolman actually holds.

- **Upload + start** → booked immediately. If the upload succeeds but the start fails, the row stays
  open and nothing is booked.
- **Plain upload** → recorded only. The spool is still created if missing, so the remaining column
  has something to show, but no consumption is written.
- **No consumption block** (Luban, `.nc`, laser/CNC) → a row with the timestamp and file name only,
  not bookable. Nothing is guessed from the E moves.

The booked amount is **editable per row**, and every change is sent to Spoolman as a *delta* against
what that row already booked — booked 120, corrected to 50, sends `use_weight: -70`. `Book` copies
the G-code value over, `Cancel` sets 0. There is no separate cancelled state: a row corrected back
to 0 is indistinguishable from one that was never booked.

A missing filament is **created automatically** — vendor, filament and spool — taking density,
diameter, colour and price per kg from the G-code so Spoolman and the slicer compute alike. Self-created
entries are marked in their comment. The tare weight stays empty because the G-code does not know it,
and the net weight is assumed to be 1000 g; correct both in Spoolman if your spools differ.

The remaining weight is computed as `initial_weight − used_weight` rather than read from Spoolman's
own `remaining_weight`, which is clamped at 0 and would hide an over-booked spool. Below
`SPOOLMAN_LOW_G` it turns orange, below zero red and bold, and a warning is logged before booking —
it never blocks a print.

Cost comes from Spoolman (`spool.price` falling back to `filament.price`, over the matching net
weight) and therefore follows the *booked* amount: correct it down and the cost drops with it.
An unknown price or an unreachable Spoolman shows `0.00`.

**Spoolman is never allowed to break a print.** Booking happens only after a successful upload; a
failure is logged, flags the row and leaves the booked amount alone so a retry sends the same delta.
The response to the slicer is untouched.

### Filament ↔ spool mapping

A slot is matched to a spool by the slicer's preset name (`filament_settings_id`) in this order:

1. a spool whose custom field `sm2_preset` holds that name — most recently used one wins
2. a spool whose filament *name* equals it, which is then stamped with `sm2_preset`
3. otherwise it is created

The custom field is registered automatically on first use. Which spool a preset points to can be
re-pointed at any time by editing `sm2_preset` in Spoolman.

### The ledger

Spoolman keeps no booking history — only `used_weight`, `first_used` and `last_used` — so this fork
keeps its own record in **`uploads.yaml`** (yaml, editable and repairable by hand), next to
`knownhosts` unless `-uploads` says otherwise. Without it neither "80 → 60 = −20" nor a repeatable
cancellation would be possible.

It is written atomically (temp file, fsync, rename) and guarded by a mutex, because an upload
appending a row and a *Book* click changing one can genuinely overlap. The uploads table *is* the retention rule: it renders the 20 newest rows, and every row
that falls out of it is deleted together with its cached G-code copy -- see `retention.go`.

> ⚠️ **The ledger is the only record of what was booked.** There is no reconciliation against
> Spoolman, so deleting it orphans past bookings: Spoolman still holds the grams while no row knows
> about them, and booking such a row again would double it. If you must start over, clear the ledger
> **and** the Spoolman entries together.

### Supported G-code

Consumption is read from the comment block written at the end of the file — `filament used [g]`,
`filament_settings_id`, `filament_colour`, `filament_type`, `filament_vendor`, `filament_density`,
`filament_diameter`, `filament_cost` — where index *i* of every array is tool `T{i}`.

Verified against **Snapmaker Orca 2.3.4**. OrcaSlicer and PrusaSlicer emit the same keys, but that
has not been tested here. Only the tail of the file is read (256 KB, widened while required keys are
missing), so a 60 MB G-code is not pulled into memory. Parsing runs on the original upload, before
SMFix. Grams are rounded once, at parse time, and stay whole numbers everywhere after.

Files without that block still get a row, just without filament data.

## Configuration

Every option is a flag with an environment-variable fallback; the flag wins. In the Docker image
`OCTOPRINT=0.0.0.0:8844` and `KNOWN_HOSTS=/data/hosts.yaml` are preset.

| Flag | Env | Default | Meaning |
|---|---|---|---|
| `-octoprint` | `OCTOPRINT` | — | listen address; **required** for the GUI and everything above |
| `-host` | `HOST` | — | printer id / IP / hostname (discovered if empty) |
| `-knownhosts` | `KNOWN_HOSTS` | next to the binary | printer + token store |
| `-start` | `START` | `false` | always start the print after upload |
| `-spoolman` | `SPOOLMAN_URL` | — | Spoolman base URL, e.g. `http://spoolman:8000`. **Empty disables bookings**; the table still records |
| `-lowg` | `SPOOLMAN_LOW_G` | `100` | low-stock threshold in grams |
| `-uploads` | `UPLOADS_FILE` | `uploads.yaml` next to `-knownhosts` | ledger file |
| `-cache` | `CACHE_DIR` | `cache/` next to `-knownhosts` | G-code copies behind the upload table |
| `-mdns` | `MDNS_NAME` | — | announce as OctoPrint via mDNS under this name (needs host networking in Docker) |
| `-mdns-iface` | `MDNS_INTERFACES` | all LAN interfaces | interfaces for the announcement, comma separated |
| `-nofix` | `NOFIX` | `false` | disable the built-in SMFix |
| `-output` | `OUTPUT_DIR` | — | also write the original and fixed G-code to disk |
| `-timeout` | `TIMEOUT` | `4s` | discovery timeout |
| `-tool1` / `-tool2` / `-bed` | `TOOL1` / `TOOL2` / `BED` | `0` | preheat temperatures |
| `-home` | `HOME` | `false` | home the printer |
| `-debug` | `DEBUG` | `false` | verbose logging |
| — | `SM2UPLOAD_TMPDIR` | `-output`, else the system's | temporary files of large uploads to J1, Artisan and U1 |
| — | `TZ` | UTC | time zone of the timestamps, e.g. `Europe/Berlin` (zone data is built in) |

## HTTP endpoints

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/` | the web GUI |
| `POST` | `/api/files/local` | slicer upload (OctoPrint API); `print=true` starts it, without it the file is only stored |
| `GET` | `/api/version` | OctoPrint handshake for slicers |
| `GET` | `/log`, `/uploads`, `/progress`, `/stock` | page fragments for the GUI's own polling |
| `POST` | `/book` | set / book / cancel one row |
| `POST` | `/row/print` | send a row's kept file to the printer and start it (*Print* / *Print again*) |
| `POST` | `/row/upload` | send a row's kept file to the printer without starting it |
| `POST` | `/row/spool` | move a row to another spool, rebooking its grams |
| `POST` | `/row/delete` | remove an upload (all its rows) and its file copy |

Everything that changes state is a POST, so no link and no browser prefetch can trigger it.

## Building and testing

```bash
go test -race ./...                         # unit tests; the ledger is concurrency-sensitive
make linux-amd64                            # or: all, all-zip, darwin-arm64, windows-amd64, ...
docker build --build-arg VERSION=dev -t sm2hub .   # the image, multi-arch with buildx
```

The parser tests can also run against complete real G-code files, which are not part of the repo:

```bash
SM2_GCODE_SAMPLES=/path/to/gcode-samples go test -run FullReal ./...
```

How the consumption block in the G-code is laid out: [docs/GCODE-FILAMENT.md](docs/GCODE-FILAMENT.md).

## Releases

A tag `vX.Y.Z` runs the tests and then publishes the Docker image `gottselig/sm2hub:X.Y.Z`
(and `:latest`) for amd64, arm64 and arm/v7, plus the binaries as a GitHub release. The release
notes are the matching section of [CHANGELOG.md](CHANGELOG.md).

## Credits and license

MIT — see [LICENSE](LICENSE). Based on [macdylan/sm2uploader](https://github.com/macdylan/sm2uploader)
and its [SMFix](https://github.com/macdylan/SMFix); not affiliated with Snapmaker.
