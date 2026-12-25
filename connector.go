package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"
)

const (
	FILE_SIZE_MIN = 1
	FILE_SIZE_MAX = 2 << 30 // 2GB
)

var (
	errFileEmpty    = errors.New("File is empty.")
	errFileTooLarge = errors.New("File is too large.")
	// errPrinterUnavailable means nothing was even attempted: no handler could
	// reach the printer. The cache names that case "Printer offline".
	errPrinterUnavailable = errors.New("printer is not available")
	// errPrinting means the printer is in the middle of a job. A new one is not
	// sent, whoever asks for it.
	errPrinting = errors.New("the printer is still printing")
	// errWrongHead: the job does not fit the module on the printer (a laser file
	// with the 3D print head mounted ...). Checked before anything is sent.
	errWrongHead = errors.New("wrong module on the printer")
)

// OnPrinterUpdate, if set, is called after a successful connect so the caller
// can persist the printer's (refreshed) token to disk. Set by main().
var OnPrinterUpdate func(*Printer)

type Payload struct {
	File      io.Reader
	Name      string
	Size      int64
	FixedFile string // path to the fixed (processed) file for streaming upload
	Print     bool   // when true, upload via /prepare_print and start the job (Luban behavior)
	Kind      string // job kind (kind.go), sent as type to /prepare_print; "" = 3DP

	// Uploaded/Started report how far a (possibly failed) upload actually got.
	// Upload() collapses everything into one error, but the consumption ledger
	// needs the difference: the file may well be on the printer while only the
	// start failed -- that gets a row without a booking.
	Uploaded bool
	Started  bool
}

func (p *Payload) SetName(name string) {
	p.Name = normalizedFilename(name)
}

func (p *Payload) ReadableSize() string {
	return humanReadableSize(p.Size)
}

// GetContent returns the content as it goes to the printer and sets Size to its
// exact length. The HTTP upload needs both before the first byte is sent.
func (p *Payload) GetContent(nofix bool) ([]byte, error) {
	rc, err := p.StreamContent(nofix)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	cont, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	p.Size = int64(len(cont))
	return cont, nil
}

// StreamContent returns an io.ReadCloser that streams the file content.
// For files that don't need post-processing, it returns the original reader directly.
// For files that need G-Code fixing and have a FixedFile on disk, it opens the
// fixed file for streaming to release memory pressure.
// Otherwise, it pipes through postProcess.
func (p *Payload) StreamContent(nofix bool) (io.ReadCloser, error) {
	if nofix || !p.ShouldBeFix() {
		// The caller owns p.File: closing the stream must not close it, the file
		// is read again afterwards for the copy behind the upload table.
		return io.NopCloser(p.File), nil
	}

	// If a fixed file was pre-saved to disk, stream from it directly
	if p.FixedFile != "" {
		f, err := os.Open(p.FixedFile)
		if err != nil {
			return nil, err
		}
		if fi, err := f.Stat(); err == nil {
			p.Size = fi.Size()
		}
		return f, nil
	}

	// For files that need post-processing, stream the fix to the pipe
	// incrementally instead of buffering the whole output in memory.
	pr, pw := io.Pipe()
	go func() {
		pw.CloseWithError(postProcessTo(pw, p.File))
	}()
	return pr, nil
}

func (p *Payload) ShouldBeFix() bool {
	// SMFix is made for sliced 3D prints; laser and CNC files go out untouched.
	return shouldBeFix(p.Name) && p.JobKind() == Kind3DP
}

// JobKind is the kind sent to /prepare_print.
func (p *Payload) JobKind() string {
	if p.Kind == "" {
		return Kind3DP
	}
	return p.Kind
}

func NewPayload(file io.Reader, name string, size int64) *Payload {
	return &Payload{
		File: file,
		Name: normalizedFilename(name),
		Size: size,
	}
}

type connector struct {
	handlers []Handler
}

type Handler interface {
	Ping(*Printer) bool
	Connect() error
	Disconnect() error
	Upload(*Payload) error
	SetToolTemperature(int, int) error
	SetBedTemperature(int, int) error
	Home() error
}

func (c *connector) RegisterHandler(h Handler) {
	c.handlers = append(c.handlers, h)
}

// Upload to upload a file to a printer
func (c *connector) Upload(printer *Printer, payload *Payload, start bool) error {
	// One upload at a time, from whichever source (Orca, GUI, "Print").
	if !TheUpload.Begin(payload.Name) {
		return errUploadBusy
	}
	defer TheUpload.End()

	// Iterate through all handlers
	for _, h := range c.handlers {
		// Check if handler can ping the printer
		if h.Ping(printer) {
			// Connect to the printer
			if err := h.Connect(); err != nil {
				return err
			}
			defer h.Disconnect()

			// Persist the (possibly refreshed) token so it survives restarts,
			// including an unclean exit that skips the shutdown defer.
			if OnPrinterUpdate != nil {
				OnPrinterUpdate(printer)
			}

			if payload.Size > FILE_SIZE_MAX {
				return errFileTooLarge
			}
			if payload.Size < FILE_SIZE_MIN {
				return errFileEmpty
			}
			// Upload the file to the printer. When a start is requested, the HTTP
			// handler uploads via /prepare_print and starts the job the way Luban does
			// (loads the file as the active print job incl. heating, then /start_print).
			payload.Print = start
			if err := h.Upload(payload); err != nil {
				return err
			}

			// A nil error means the file reached the printer. Started is left to
			// the handler on purpose: the HTTP handler confirms a real start (the
			// upload can succeed while the start is rejected), and SACP/Moonraker
			// don't start at all -- so a start request there must not be booked as
			// started.
			payload.Uploaded = true
			if start && !payload.Started {
				log.Printf("'%s' is on the printer, but starting is only supported on the Snapmaker 2.0 -- start it on the touchscreen", payload.Name)
			}

			// Return nil if successful
			return nil
		}
	}
	// Return error if printer is not available
	return fmt.Errorf("%w: %s", errPrinterUnavailable, printer.IP)
}

func (c *connector) PreHeatCommands(printer *Printer, tool_1_temperature int, tool_2_temperature int, bed_temperature int, home bool) error {
	// Iterate through all handlers
	for _, h := range c.handlers {
		// Check if handler can ping the printer
		if h.Ping(printer) {
			// Connect to the printer
			if err := h.Connect(); err != nil {
				return err
			}
			defer h.Disconnect()

			// Send the GCode command to the printer
			if tool_1_temperature > 0 {
				if err := h.SetToolTemperature(0, tool_1_temperature); err != nil {
					return err
				}
			}
			if tool_2_temperature > 0 {
				if err := h.SetToolTemperature(1, tool_2_temperature); err != nil {
					return err
				}
			}
			if bed_temperature > 0 {
				if err := h.SetBedTemperature(0, bed_temperature); err != nil {
					return err
				}
				if err := h.SetBedTemperature(1, bed_temperature); err != nil {
					return err
				}
			}
			if home {
				if err := h.Home(); err != nil {
					return err
				}
			}
			// Return nil if successful
			return nil
		}
	}
	// Return error if printer is not available
	return fmt.Errorf("%w: %s", errPrinterUnavailable, printer.IP)
}

var Connector = &connector{}

// ping the printer to see if it is available
func ping(ip string, port string, timeout int) bool {
	if timeout <= 0 {
		timeout = 2
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, port), time.Second*time.Duration(timeout))
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
