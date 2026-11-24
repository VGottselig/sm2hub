package main

import (
	"errors"
	"fmt"
	"html"
	"strings"
	"sync"
	"time"
)

// errUploadBusy rejects an upload while another one is still on its way to the
// printer. Parallel uploads share the printer's single connection, slow each
// other down and would each start the print again when they finish.
var errUploadBusy = errors.New("another upload to the printer is still running")

const (
	phaseConnecting = "connecting"
	phasePreparing  = "preparing G-code"
	phaseSending    = "sending"
	phaseStarting   = "starting print"
)

// uploadState is both the lock that allows one upload at a time and the source
// of the progress bar on the status page.
type uploadState struct {
	mu        sync.Mutex
	active    bool
	file      string
	phase     string
	sent      int64
	total     int64
	sendStart time.Time
}

// TheUpload is the upload currently on its way to the printer, if any.
var TheUpload = &uploadState{}

// Begin claims the single upload slot; false means an upload is already running.
func (u *uploadState) Begin(file string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.active {
		return false
	}
	u.active, u.file, u.phase = true, file, phaseConnecting
	u.sent, u.total, u.sendStart = 0, 0, time.Time{}
	return true
}

// End releases the slot.
func (u *uploadState) End() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.active = false
}

// Running reports whether an upload holds the slot.
func (u *uploadState) Running() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.active
}

// Phase switches to a step that has no percentage of its own.
func (u *uploadState) Phase(phase string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.phase = phase
}

// Sending records how many bytes are out.
func (u *uploadState) Sending(sent, total int64) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.phase != phaseSending {
		u.phase, u.sendStart = phaseSending, time.Now()
	}
	u.sent, u.total = sent, total
}

// HTML renders the progress bar, or nothing when no upload is running.
func (u *uploadState) HTML() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.active {
		return ""
	}
	perc, text := 0.0, u.phase+" …"
	class := "bar busy"
	switch {
	case u.phase == phaseSending && u.total > 0:
		class = "bar"
		perc = float64(u.sent) / float64(u.total) * 100
		if perc > 100 {
			perc = 100
		}
		parts := []string{
			fmt.Sprintf("%.0f %%", perc),
			humanReadableSize(u.sent) + " of " + humanReadableSize(u.total),
		}
		if left, ok := u.timeLeft(); ok {
			parts = append(parts, left+" left")
		}
		text = strings.Join(parts, " · ")
	case u.phase == phaseStarting:
		perc = 100
	}
	return `<div class="prog"><div class="prog-t"><span>` + html.EscapeString(u.file) + `</span><span>` +
		html.EscapeString(text) + `</span></div><div class="` + class + `"><i style="width:` +
		fmt.Sprintf("%.1f", perc) + `%"></i></div></div>`
}

// timeLeft extrapolates from the average rate so far. The first seconds are
// skipped: socket buffers swallow the start far faster than the printer reads.
func (u *uploadState) timeLeft() (string, bool) {
	elapsed := time.Since(u.sendStart)
	if u.sent <= 0 || u.sent >= u.total || elapsed < 5*time.Second {
		return "", false
	}
	left := time.Duration(float64(elapsed) * float64(u.total-u.sent) / float64(u.sent)).Round(time.Second)
	if left >= time.Minute {
		return fmt.Sprintf("%d min %02d s", int(left.Minutes()), int(left.Seconds())%60), true
	}
	return fmt.Sprintf("%d s", int(left.Seconds())), true
}
