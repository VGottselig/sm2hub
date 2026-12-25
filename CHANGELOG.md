# Changelog

Versions of this fork. Up to 3.3 the numbers belong to the original project
[macdylan/sm2uploader](https://github.com/macdylan/sm2uploader); 4.0.0 is the first release of
the fork.

## 4.1.0

**All of upstream 3.2 and 3.3**
- J1, Artisan: replies that arrive in several TCP segments no longer abort the connection.
- J1, Artisan, U1: large files go through a temporary file instead of being held in memory
  (`SM2UPLOAD_TMPDIR` sets the directory).
- U1: uploads carry a SHA256 checksum, so the printer rejects damaged files.
- PrusaSlicer 2.10 and newer are no longer taken for older than 2.8.
- `-h` is grouped and explains every option and environment variable, clearer error messages.

**Fixed**
- `-output` on a Snapmaker 2.0: the original was already read when the upload began, so the file
  could not be sent; now the fixed file is sent.
- J1, Artisan, U1: the copy for *Print again* could be missing after large uploads.
- A print start requested for a J1, Artisan or U1 now leaves a note in the log: sm2hub can only
  upload there, the start happens on the touchscreen. The README used to promise more.

**Docs:** screenshots, a compose file with Spoolman, a table of what works on which printer.

## 4.0.1

**The fork is now called sm2hub.** Up to 4.0.0 it had the same name as the original project.

- New names: repository `VGottselig/sm2hub` (old links redirect), Docker image `gottselig/sm2hub`,
  binaries `sm2hub-<os>-<arch>`, mDNS host `sm2hub.local`.
- Switching: replace the image `gottselig/sm2uploader` by `gottselig/sm2hub` and keep the `/data`
  volume. Options, environment variables, files and the Spoolman field `sm2_preset` are unchanged.
  The old image was removed from Docker Hub.
- The mDNS record still says `model=sm2uploader` and keeps its `uuid`, so programs that look for it
  keep working.
- Fixed: `start-octoprint.bat` looked for file names that are not in the Windows downloads.

## 4.0.0

First release of the fork, built on upstream 3.1 (these notes first said 3.3, which was wrong).

**Start prints from the slicer**
- Upload and start in one go (`print=true` from the slicer, `-start`, or the GUI checkbox), with
  the same `prepare_print` → `start_print` sequence as Snapmaker Luban, so the heating runs.
- After the start, `/status` confirms that the printer loaded this very file; otherwise the upload
  is reported as failed instead of a false "Upload finished".
- Exact upload size for SMFix-processed files (large fixed files used to arrive incomplete).
- Only one upload at a time, a progress bar, and no upload while the printer is printing.

**Web GUI** (`http://<host>:8844`)
- Upload form, live log (colour-coded) and an upload table that refresh themselves.
- An upload without start stays on sm2uploader ("only sm2") and can be printed later from its row;
  so does an upload+start that never reached the printer, with the reason.
- Row menu: *Print*, *Print again*, *Change filament …*, *Delete*.
- Filament stock as colour chips (multi-colour spools as gradients).

**Filament bookings to Spoolman** (optional, `SPOOLMAN_URL`)
- Consumption per tool is read from the G-code (OrcaSlicer comment block) and booked when a
  print starts; every row is editable and changes are sent as deltas.
- Missing vendors, filaments and spools are created from the G-code (density, diameter, colour,
  price); presets are mapped to spools via the custom field `sm2_preset`.
- Own ledger `uploads.yaml` (atomic writes), the 20 newest rows are kept with their G-code copies.

**Laser and CNC**
- Job kind (3D print, laser, CNC) from the Luban header or the file extension, one table tab per
  kind, sent with the right `type` and as `.nc` / `.cnc`.
- A job for another module than the one mounted is refused before anything is sent.

**Connection**
- The printer token is saved as soon as it is obtained and survives restarts; a `403` from
  `/connect` means "busy" and keeps the token; waiting for the touchscreen is capped at 5 minutes.
- mDNS announcement as OctoPrint (`_octoprint._tcp`, `-mdns` / `MDNS_NAME`) with a stable `uuid`,
  so slicers and Home Assistant find it.

**Packaging**
- Multi-arch Docker image `gottselig/sm2uploader` (amd64, arm64, arm/v7) with `/data` as the
  only volume, released together with the binaries on every version tag.
- Timestamps follow `TZ` (zone data is built in) instead of a fixed time zone.
- HTTP timeouts are set per request; they used to be set on the shared client, which raced
  with the status heartbeat and could cut a running upload short.
