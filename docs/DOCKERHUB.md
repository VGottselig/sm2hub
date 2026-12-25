# sm2uploader

Send G-code from any slicer to your Snapmaker over WiFi and **start the print right away** — no
tapping on the touchscreen. sm2uploader poses as an OctoPrint server, so OrcaSlicer, PrusaSlicer,
SuperSlicer and Cura can use it as a printer. A small web GUI shows the log, your uploads and, with
[Spoolman](https://github.com/Donkie/Spoolman), books the filament each print used.

Snapmaker 2.0 (A150 / A250 / A350), J1 and Artisan · amd64, arm64, arm/v7 (Raspberry Pi)

Source and full documentation: **[github.com/VGottselig/sm2uploader](https://github.com/VGottselig/sm2uploader)**

- **Print from the slicer:** upload and start with the same sequence as Snapmaker Luban, then a
  check that the printer really loaded the file.
- **Authorize once:** the touchscreen *Allow* is needed a single time; the token survives restarts.
- **Web GUI:** upload form, live log, progress bar, last uploads with *Print again*.
- **Upload now, print later:** a plain *Upload* is kept and printed from the table later.
- **Spoolman bookings (optional):** filament per tool from the G-code, correctable per row, missing
  spools created automatically.
- **Laser and CNC:** recognized, sent as `.nc` / `.cnc`, refused if the wrong module is mounted.
- **Discoverable:** announces itself as OctoPrint via mDNS.

## Quick start

```yaml
services:
  sm2uploader:
    image: gottselig/sm2uploader:latest
    container_name: sm2uploader
    restart: unless-stopped
    command: ["-host", "192.168.1.50"]       # your Snapmaker
    environment:
      TZ: Europe/Berlin
      # SPOOLMAN_URL: http://spoolman:8000   # optional: filament bookings
      # MDNS_NAME: sm2uploader (A350)        # optional: be discovered (needs network_mode: host)
    ports:
      - "8844:8844"                          # web GUI + OctoPrint API
    volumes:
      - sm2_data:/data                       # token, upload ledger, G-code copies – keep it

volumes:
  sm2_data:
```

`docker compose up -d`, open `http://<docker-host>:8844`, send the first job and confirm **Allow**
on the touchscreen once. In the slicer add an **OctoPrint** printer with the URL
`http://<docker-host>:8844` (any or no API key). *Print* uploads and starts, *Upload* keeps the
file for later.

Update with `docker compose pull && docker compose up -d`.

## Tags

- `latest` – the latest release
- `X.Y.Z` – a fixed version ([changelog](https://github.com/VGottselig/sm2uploader/blob/master/CHANGELOG.md))

## Volume and options

`/data` holds the printer token (`hosts.yaml`), the upload ledger (`uploads.yaml`) and the G-code
copies behind the table. All options are flags (in `command:`) or environment variables, listed
in the [README](https://github.com/VGottselig/sm2uploader#configuration).

MIT licensed, based on [macdylan/sm2uploader](https://github.com/macdylan/sm2uploader). Not
affiliated with Snapmaker.
