package main

import (
	"fmt"
	"html"
	"math"
	"sort"
	"strconv"
	"strings"
)

// uploadRowsRendered is how many ledger rows the table shows. It is not only a
// display limit: the table is the retention rule (retention.go), so a row that
// falls out of it is deleted, together with its G-code copy.
const uploadRowsRendered = 20

// currencySymbols keeps the common codes short in the table.
var currencySymbols = map[string]string{"EUR": "€", "USD": "$", "GBP": "£", "CHF": "CHF"}

// uploadsHint tells what the table shows -- and that it is also the retention
// rule, so nobody wonders where an old row went.
func uploadsHint() string {
	if TheLedger == nil {
		return ""
	}
	if TheLedger.Len() == 0 {
		return ""
	}
	return fmt.Sprintf("(newest %d per tab only — everything older is deleted with its file)", uploadRowsRendered)
}

// recentByKind returns the rows each tab shows: the n newest of every job kind,
// newest first. It is also the retention rule (retention.go).
func recentByKind(n int) map[string][]UploadRow {
	out := map[string][]UploadRow{}
	if TheLedger == nil {
		return out
	}
	for _, r := range TheLedger.Recent(TheLedger.Len()) {
		k := rowKind(r)
		if len(out[k]) < n {
			out[k] = append(out[k], r)
		}
	}
	return out
}

// uploadsHTML renders the upload table: one row per (upload x slot), newest
// first. The amount appears twice on purpose -- on the left the immutable G-Code
// value, on the right what Spoolman actually holds.
func uploadsHTML() string {
	if TheLedger == nil {
		return `<p class="empty">Ledger not initialised.</p>`
	}
	newest := TheLedger.Recent(1)
	if len(newest) == 0 {
		return `<p class="empty">No uploads recorded yet.</p>`
	}
	groups := recentByKind(uploadRowsRendered)

	// One tab per job kind. The page script shows the remembered tab; without
	// script (and on first visit) the kind of the newest upload is open.
	def := rowKind(newest[0])
	var b strings.Builder
	b.WriteString(`<div class="tabs" data-default="` + def + `">`)
	for _, k := range kinds {
		on := ""
		if k == def {
			on = " on"
		}
		b.WriteString(`<button type="button" class="tab` + on + `" data-tab="` + k + `">` + kindLabel(k) +
			` <span class="cnt">` + strconv.Itoa(len(groups[k])) + `</span></button>`)
	}
	b.WriteString(`</div>`)
	for _, k := range kinds {
		hidden := ""
		if k != def {
			hidden = " hidden"
		}
		b.WriteString(`<div class="pane" data-pane="` + k + `"` + hidden + `>`)
		switch {
		case len(groups[k]) == 0:
			b.WriteString(`<p class="empty">No ` + strings.ToLower(kindLabel(k)) + ` jobs yet.</p>`)
		case k == Kind3DP:
			writePrintTable(&b, groups[k])
		default:
			writeJobTable(&b, groups[k])
		}
		b.WriteString(`</div>`)
	}
	return b.String()
}

// writeJobTable is the table of laser and CNC jobs: no filament, so time, file,
// job time and the menu (start, upload to the printer, delete).
func writeJobTable(b *strings.Builder, rows []UploadRow) {
	b.WriteString(`<table class="tbl"><thead><tr>` +
		`<th>Time</th><th>File</th><th class="num">Size</th><th>Job time</th><th>Action</th>` +
		`</tr></thead><tbody>`)
	for _, r := range rows {
		b.WriteString(`<tr>`)
		b.WriteString(`<td class="nw">` + html.EscapeString(r.Time.In(berlinLoc()).Format("02 Jan 15:04")) + `</td>`)
		b.WriteString(`<td class="file" title="` + html.EscapeString(r.File) + `">` + storedTagHTML(r) + html.EscapeString(r.File) + `</td>`)
		b.WriteString(`<td class="num nw">` + html.EscapeString(humanReadableSize(r.Size)) + `</td>`)
		if r.PrintTime != "" {
			b.WriteString(`<td class="nw">` + html.EscapeString(r.PrintTime) + `</td>`)
		} else {
			b.WriteString(`<td class="dim">—</td>`)
		}
		if menu := rowMenuHTML(r); menu != "" {
			b.WriteString(`<td class="act">` + menu + `</td>`)
		} else {
			b.WriteString(`<td class="dim">—</td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table>`)
}

// writePrintTable is the 3D print table with filament and booking.
func writePrintTable(b *strings.Builder, rows []UploadRow) {
	// No tool and no status column: the tool is implied by the filament name, and
	// booked/open is read off the "gebucht g" column. Only a failed booking needs
	// its own marker, which sits in that same column.
	b.WriteString(`<table class="tbl"><thead><tr>` +
		`<th>Time</th><th>File</th><th>Filament</th>` +
		`<th class="num">G-code g</th><th class="num">booked g</th><th class="num">remaining g</th>` +
		`<th>Print time</th><th class="num">Cost</th><th>Action</th>` +
		`</tr></thead><tbody>`)
	// Recent is newest first by ledger order, which is time order: new uploads
	// are appended, migrated older rows are inserted at their time.
	for _, r := range rows {
		writeUploadRow(b, r)
	}
	b.WriteString(`</tbody></table>`)
}

func writeUploadRow(b *strings.Builder, r UploadRow) {
	formID := "f-" + r.ID
	b.WriteString(`<tr>`)
	b.WriteString(`<td class="nw">` + html.EscapeString(r.Time.In(berlinLoc()).Format("02 Jan 15:04")) + `</td>`)
	b.WriteString(`<td class="file" title="` + html.EscapeString(r.File) + `">` + storedTagHTML(r) + html.EscapeString(r.File) + `</td>`)

	if r.NoFilament {
		b.WriteString(`<td class="dim">no consumption block</td>`)
		b.WriteString(`<td class="num dim">—</td><td class="num dim">—</td><td class="num dim">—</td>`)
		b.WriteString(`<td class="dim">—</td><td class="num dim">—</td>`)
		if menu := rowMenuHTML(r); menu != "" {
			b.WriteString(`<td class="act">` + menu + `</td>`)
		} else {
			b.WriteString(`<td class="dim">—</td>`)
		}
		b.WriteString(`</tr>`)
		return
	}

	b.WriteString(`<td>` + filamentHTML(r) + spoolChangeHTML(r) + `</td>`)
	b.WriteString(`<td class="num">` + strconv.Itoa(r.GcodeG) + `</td>`)

	// Editable booked amount; the buttons live in the last cell and reach this
	// input through the HTML form owner attribute. data-g carries the G-code
	// amount so the JS can pick the one relevant action while typing. A failed
	// booking is flagged right here -- there is no status column to carry it.
	b.WriteString(`<td class="num"><input class="g" form="` + formID + `" data-g="` + strconv.Itoa(r.GcodeG) +
		`" type="number" name="g" min="0" step="1" value="` +
		strconv.Itoa(r.BookedG) + `">` + errorMarkHTML(r) + `</td>`)

	b.WriteString(`<td class="num">` + remainingHTML(r) + `</td>`)
	b.WriteString(`<td class="nw">` + html.EscapeString(r.PrintTime) + `</td>`)
	b.WriteString(`<td class="num">` + costHTML(r) + `</td>`)

	// Exactly one booking action shows at a time, driven by the amount in the
	// field: 0 -> Book, == G-code -> Cancel, else -> Set. Rendered correct up
	// front (no flash, works without JS); sm2act() in the page keeps it in sync
	// while the user types. Everything rarer lives in the "⋯" menu next to it.
	active := activeAct(r.BookedG, r.GcodeG)
	b.WriteString(`<td class="act"><form id="` + formID + `" method="POST" action="/book">` +
		`<input type="hidden" name="id" value="` + html.EscapeString(r.ID) + `">` +
		`<button data-act="book" name="action" value="book" title="set to the G-code amount"` + actHidden("book", active) + `>Book</button>` +
		`<button data-act="set" name="action" value="set" title="book the amount entered"` + actHidden("set", active) + `>Set</button>` +
		`<button data-act="cancel" name="action" value="cancel" class="danger" title="refund back to 0 g"` + actHidden("cancel", active) + `>Cancel</button>` +
		`</form>`)
	b.WriteString(rowMenuHTML(r))
	b.WriteString(`</td>`)
	b.WriteString(`</tr>`)
}

// rowMenuHTML is the "⋯" menu of a row: the actions that are needed now and then
// and would otherwise crowd the cell. A native <details>, so it opens without
// JS; the page script only closes it on an outside click and flips it upwards
// near the bottom of the table. No entries, no menu.
func rowMenuHTML(r UploadRow) string {
	var items []string
	// The file is still in the cache while this row is in the table, so it can go
	// to the printer a second time. That is a full new print: it books again, in a
	// new row.
	if btn := reprintHTML(r); btn != "" {
		items = append(items, btn)
	}
	if btn := sendHTML(r); btn != "" {
		items = append(items, btn)
	}
	if spoolChangeHTML(r) != "" {
		items = append(items, `<button type="button" data-chg title="book this row on another spool">Change filament …</button>`)
	}
	ask := "Delete " + r.File + " from the table, with its file copy?"
	if r.BookedG != 0 {
		ask += " The booking stays in Spoolman -- cancel first to refund it."
	}
	items = append(items, deleteFormHTML("/row/delete", r.ID, ask))
	return menuHTML(items)
}

// menuHTML wraps menu entries into the "⋯" dropdown.
func menuHTML(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return `<details class="more"><summary title="more actions">⋯</summary><div class="menu">` +
		strings.Join(items, "") + `</div></details>`
}

// deleteFormHTML is the Delete entry. It asks first (the browser's confirm), so
// a stray click in the menu removes nothing.
func deleteFormHTML(action, id, ask string) string {
	js := strings.NewReplacer("\\", "\\\\", "'", "\\'").Replace(ask)
	return `<form method="POST" action="` + action + `" onsubmit="return confirm('` + html.EscapeString(js) + `')">` +
		`<input type="hidden" name="id" value="` + html.EscapeString(id) + `">` +
		`<button type="submit" class="danger" title="remove from the table">Delete</button></form>`
}

// filamentHTML is the filament cell's label. A spool chosen by hand shows that
// spool (name and colour from Spoolman) -- the preset from the G-code would be
// the wrong answer then; it stays available as the tooltip.
func filamentHTML(r UploadRow) string {
	if r.SpoolManual && TheSpoolman != nil {
		if sp := TheSpoolman.CachedSpool(r.SpoolID); sp != nil {
			return `<span class="fl" title="chosen by hand — G-code preset: ` + html.EscapeString(r.Preset) + `">` +
				`<span class="sw" style="` + swatchStyle(sp.Filament) + `"></span>` +
				html.EscapeString(spoolName(*sp)) + ` <span class="dim">✎</span></span>`
		}
	}
	return `<span class="fl">` + swatchHTML(r.Colour) + html.EscapeString(r.Preset) + `</span>`
}

// spoolChangeHTML is the hidden spool picker inside the filament cell. "Change
// filament …" in the menu reveals it; only OK posts, so nothing is rebooked by
// accident. Empty when there is nothing to choose from.
func spoolChangeHTML(r UploadRow) string {
	if r.NoFilament || TheSpoolman == nil {
		return ""
	}
	spools := TheSpoolman.cachedSpools()
	if len(spools) == 0 {
		return ""
	}
	current := r.SpoolID
	if current == 0 || (!r.SpoolManual && r.BookedG == 0) {
		if sp := pickSpool(spools, r.Preset); sp != nil {
			current = sp.ID
		}
	}

	type opt struct {
		id   int
		name string
	}
	var opts []opt
	for _, sp := range spools {
		if sp.Archived {
			continue
		}
		name := spoolName(sp)
		if rem, ok := RemainingG(&sp); ok {
			name += " — " + strconv.Itoa(int(math.Round(rem))) + " g"
		}
		opts = append(opts, opt{sp.ID, name})
	}
	sort.SliceStable(opts, func(i, j int) bool { return strings.ToLower(opts[i].name) < strings.ToLower(opts[j].name) })

	var b strings.Builder
	b.WriteString(`<form class="chg" method="POST" action="/row/spool" hidden>` +
		`<input type="hidden" name="id" value="` + html.EscapeString(r.ID) + `"><select name="spool">`)
	for _, o := range opts {
		sel := ""
		if o.id == current {
			sel = " selected"
		}
		b.WriteString(`<option value="` + strconv.Itoa(o.id) + `"` + sel + `>` + html.EscapeString(o.name) + `</option>`)
	}
	b.WriteString(`</select><button type="submit" title="refund on the old spool, book on this one">OK</button>` +
		`<button type="button" data-chg-back>Back</button></form>`)
	return b.String()
}

// reprintHTML is the "Print again" button for a printed row whose G-code copy is
// still cached. No copy, no button -- the alternative would be a dead link.
func reprintHTML(r UploadRow) string {
	if r.FileID == "" {
		return ""
	}
	if _, ok := CacheGet(r.FileID); !ok {
		return ""
	}
	label, title := "Print again", "send this file to the printer again and start it (books the filament again)"
	if r.Stored {
		label, title = "Print", "send this file to the printer, start it and book this row"
	}
	if rowKind(r) != Kind3DP {
		label, title = "Upload and start again", "send this file to the printer again and start the job"
		if r.Stored {
			label, title = "Upload and start", "send this file to the printer and start the job"
		}
	}
	disabled := ""
	if TheUpload.Running() {
		disabled, title = " disabled", errUploadBusy.Error()
	}
	return `<form method="POST" action="/row/print">` +
		`<input type="hidden" name="id" value="` + html.EscapeString(r.ID) + `">` +
		`<button type="submit" title="` + title + `"` + disabled + `>` + label + `</button>` +
		`</form>`
}

// sendHTML is "Upload to printer": the cached file goes to the printer without
// a start. Nothing is booked, no row is added.
func sendHTML(r UploadRow) string {
	if r.FileID == "" {
		return ""
	}
	if _, ok := CacheGet(r.FileID); !ok {
		return ""
	}
	title, disabled := "send this file to the printer without starting it", ""
	if TheUpload.Running() {
		disabled, title = " disabled", errUploadBusy.Error()
	}
	return `<form method="POST" action="/row/upload">` +
		`<input type="hidden" name="id" value="` + html.EscapeString(r.ID) + `">` +
		`<button type="submit" title="` + title + `"` + disabled + `>Upload to printer</button>` +
		`</form>`
}

// storedTagHTML flags a row whose file is on sm2uploader only -- an Orca "Upload"
// without start, or an Upload+Start that never reached the printer. The latter
// carries a warning sign with the reason as its tooltip.
func storedTagHTML(r UploadRow) string {
	if !r.Stored {
		return ""
	}
	if r.UploadError != "" {
		return `<span class="tag tag-err" title="NOT on the printer: ` + html.EscapeString(r.UploadError) +
			` — use Print in the menu">&#9888; only sm2</span>`
	}
	if r.OnPrinter {
		return `<span class="tag" title="sent to the printer, not started — Print / Upload and start in the menu starts it">on printer</span>`
	}
	return `<span class="tag" title="stored on sm2uploader only, not sent to the printer">only sm2</span>`
}

// activeAct picks the single action to show for a booked amount, mirroring the
// JS in the page: 0 -> book, == G-code -> cancel, else -> set. The order matters
// so a G-code amount of 0 (sub-gram print rounded down) resolves to book.
func activeAct(booked, gcode int) string {
	switch {
	case booked == 0:
		return "book"
	case booked == gcode:
		return "cancel"
	default:
		return "set"
	}
}

// actHidden hides every action button except the active one.
func actHidden(act, active string) string {
	if act == active {
		return ""
	}
	return ` style="display:none"`
}

// swatchHTML is the colour box in front of the filament name (from
// filament_colour). It always gets a thin border so white does not vanish.
func swatchHTML(colour string) string {
	if colour == "" {
		return ""
	}
	return `<span class="sw" style="background:` + html.EscapeString(colour) + `"></span>`
}

// remainingHTML shows the remaining weight of the spool after this booking. A
// booked row keeps the frozen value; a row that was not booked yet shows the
// spool's current level (its booking is 0, so it is the same number).
func remainingHTML(r UploadRow) string {
	var (
		value float64
		known bool
	)
	if r.RemainingAfterG != nil {
		value, known = float64(*r.RemainingAfterG), true
	} else if TheSpoolman != nil && r.SpoolManual {
		if sp := TheSpoolman.CachedSpool(r.SpoolID); sp != nil {
			value, known = RemainingG(sp)
		}
	} else if TheSpoolman != nil && r.Preset != "" {
		value, known = TheSpoolman.RemainingByPreset(r.Preset)
	}
	if !known {
		return `<span class="dim">—</span>`
	}
	// Spoolman may hold fractions (bookings made through its own UI) -- round for
	// display only, never write it back.
	text := strconv.Itoa(int(math.Round(value)))
	switch {
	case value < 0:
		return `<span class="neg">` + text + `</span>`
	case value < float64(SpoolmanLowG):
		return `<span class="warn">` + text + `</span>`
	}
	return text
}

// costHTML computes from Spoolman data, so the cost follows the *booked* amount:
// correct 120 down to 50 and it drops with it. Anything unknown shows 0.
func costHTML(r UploadRow) string {
	var perG float64
	if TheSpoolman != nil {
		perG = TheSpoolman.PricePerG(r.SpoolID)
	}
	cost := perG * float64(r.BookedG)

	symbol := "€"
	if TheSpoolman != nil {
		cur := TheSpoolman.Currency()
		if s, ok := currencySymbols[cur]; ok {
			symbol = s
		} else if cur != "" {
			symbol = cur
		}
	}
	return html.EscapeString(fmt.Sprintf("%.2f %s", cost, symbol))
}

// errorMarkHTML flags a failed booking. Booked and open are obvious from the
// gram value itself, an error is not -- so it gets a marker with the message as
// its tooltip.
func errorMarkHTML(r UploadRow) string {
	if r.Status != StatusFailure {
		return ""
	}
	msg := r.Error
	if msg == "" {
		msg = "booking failed"
	}
	return `<span class="st-err" title="` + html.EscapeString(msg) + `">&#9888;</span>`
}
