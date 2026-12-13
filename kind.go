package main

// Job kinds. The Snapmaker 2.0 runs 3D printing, laser and CNC jobs, and
// /prepare_print must be told which one a file is -- Luban sends exactly these
// values (SstpHttpChannel.uploadGcodeFile: '3DP', 'Laser', 'CNC'). A laser or CNC
// file announced as 3DP is loaded as a print job.
import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	Kind3DP   = "3DP"
	KindLaser = "Laser"
	KindCNC   = "CNC"
)

// kinds is the order of the tabs in the uploads table.
var kinds = []string{Kind3DP, KindLaser, KindCNC}

// kindLabel is the tab title of a kind.
func kindLabel(kind string) string {
	switch kind {
	case KindLaser:
		return "Laser"
	case KindCNC:
		return "CNC"
	}
	return "3D print"
}

// headerScanBytes bounds the header scan. Luban writes its header (";Header
// Start" ... ";Header End") at the very top, thumbnail included; 256 KB is
// plenty and keeps big files cheap.
const headerScanBytes = 256 << 10

// FileHeader is what the top of a file tells about the job.
type FileHeader struct {
	Kind      string // Kind3DP, KindLaser or KindCNC
	PrintTime string // from Luban's ";estimated_time(s):", "" if unknown
}

// ReadFileHeader reads the job kind from the Luban header (";header_type: laser"
// / "cnc" / "3dp") and always seeks back to the start. Without a header the
// extension decides: Luban saves laser jobs as .nc and CNC jobs as .cnc;
// everything else (Orca G-code) is a 3D print.
func ReadFileHeader(rs io.ReadSeeker, name string) FileHeader {
	h := FileHeader{}
	if rs != nil {
		if _, err := rs.Seek(0, io.SeekStart); err == nil {
			h = scanHeader(io.LimitReader(rs, headerScanBytes))
			rs.Seek(0, io.SeekStart)
		}
	}
	if h.Kind == "" {
		h.Kind = kindFromExt(name)
	}
	return h
}

func scanHeader(r io.Reader) FileHeader {
	h := FileHeader{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20) // thumbnail lines are long
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, ";") {
			break // first command: the header is over
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(line, ";"), ":")
		if !ok {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		switch key {
		case "header_type":
			h.Kind = kindFromHeader(value)
		case "estimated_time(s)":
			if s, err := strconv.ParseFloat(value, 64); err == nil && s > 0 {
				h.PrintTime = formatSeconds(s)
			}
		}
	}
	return h
}

func kindFromHeader(v string) string {
	switch strings.ToLower(v) {
	case "laser":
		return KindLaser
	case "cnc":
		return KindCNC
	case "3dp", "printing":
		return Kind3DP
	}
	return ""
}

func kindFromExt(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".nc":
		return KindLaser
	case ".cnc":
		return KindCNC
	}
	return Kind3DP
}

// kindForHead maps the headType the printer reports on /connect (the numbers
// Luban's SstpHttpChannel uses) to a job kind; "" when unknown.
func kindForHead(headType int) string {
	switch headType {
	case 1, 5:
		return Kind3DP
	case 2, 8:
		return KindCNC
	case 3, 4, 6, 7, 9:
		return KindLaser
	}
	return ""
}

// rowKind is the kind of a ledger row; rows from older versions have none and
// were 3D prints.
func rowKind(r UploadRow) string {
	if r.Kind == "" {
		return Kind3DP
	}
	return r.Kind
}

// formatSeconds renders a duration the way Orca writes it: "1h 2m 3s".
func formatSeconds(s float64) string {
	total := int(s + 0.5)
	hh, mm, ss := total/3600, total/60%60, total%60
	switch {
	case hh > 0:
		return fmt.Sprintf("%dh %dm %ds", hh, mm, ss)
	case mm > 0:
		return fmt.Sprintf("%dm %ds", mm, ss)
	}
	return fmt.Sprintf("%ds", ss)
}

// jobFileName is the name a job is sent to the printer under: laser jobs end in .nc,
// CNC jobs in .cnc (as Luban saves them; the printer ignores a .gcode file while the
// laser is mounted), 3D prints keep their name.
func jobFileName(name, kind string) string {
	var ext string
	switch kind {
	case KindLaser:
		ext = ".nc"
	case KindCNC:
		ext = ".cnc"
	default:
		return name
	}
	stem := name
	switch strings.ToLower(filepath.Ext(name)) {
	case ".gcode", ".gco", ".g", ".nc", ".cnc":
		stem = strings.TrimSuffix(name, filepath.Ext(name))
	}
	return stem + ext
}
