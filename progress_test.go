package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/imroc/req/v3"
)

// blockingHandler is a printer that keeps an upload running until released.
type blockingHandler struct {
	uploads int32
	entered chan struct{}
	release chan struct{}
	err     error
}

func (h *blockingHandler) Ping(*Printer) bool { return true }
func (h *blockingHandler) Connect() error     { return nil }
func (h *blockingHandler) Disconnect() error  { return nil }
func (h *blockingHandler) Upload(*Payload) error {
	atomic.AddInt32(&h.uploads, 1)
	h.entered <- struct{}{}
	<-h.release
	return h.err
}
func (h *blockingHandler) SetToolTemperature(int, int) error { return nil }
func (h *blockingHandler) SetBedTemperature(int, int) error  { return nil }
func (h *blockingHandler) Home() error                       { return nil }
func (h *blockingHandler) StartPrint() error                 { return nil }

func withFreshUpload(t *testing.T) {
	old, oldCb := TheUpload, OnPrinterUpdate
	TheUpload, OnPrinterUpdate = &uploadState{}, nil
	t.Cleanup(func() { TheUpload, OnPrinterUpdate = old, oldCb })
}

// A second print while one is running is rejected without touching the printer,
// and the slot is free again afterwards -- also when the upload failed.
func TestOnlyOneUploadAtATime(t *testing.T) {
	withFreshUpload(t)
	h := &blockingHandler{entered: make(chan struct{}, 9), release: make(chan struct{}), err: errors.New("connection reset")}
	c := &connector{handlers: []Handler{h}}
	up := func() error {
		return c.Upload(&Printer{}, NewPayload(strings.NewReader("G1\n"), "a.gcode", 3), true)
	}

	first := make(chan error, 1)
	go func() { first <- up() }()
	<-h.entered

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := up(); !errors.Is(err, errUploadBusy) {
				t.Errorf("err = %v, want errUploadBusy", err)
			}
		}()
	}
	wg.Wait()
	if n := atomic.LoadInt32(&h.uploads); n != 1 {
		t.Errorf("%d uploads reached the printer, want 1", n)
	}
	close(h.release)
	if err := <-first; err == nil {
		t.Error("the first upload should report its own error")
	}
	if TheUpload.Running() {
		t.Error("slot still taken after a failed upload")
	}
	if err := up(); errors.Is(err, errUploadBusy) {
		t.Error("slot not released")
	}
}

// Orca's print during a running upload must not be lost: it is stored.
func TestBusyUploadIsStored(t *testing.T) {
	withCacheDir(t)
	if !shouldStore(errUploadBusy, NewPayload(nil, "a.gcode", 3)) {
		t.Error("a print rejected as busy should be kept on sm2uploader")
	}
	if got := uploadFailure(errUploadBusy); !strings.Contains(got, "another upload") {
		t.Errorf("reason = %q", got)
	}
}

func TestPrintButtonLockedWhileUploading(t *testing.T) {
	withFreshUpload(t)
	withCacheDir(t)
	e, err := cacheFromUpload(strings.NewReader("G1\n"), "a.gcode", CacheKindHeld)
	if err != nil {
		t.Fatal(err)
	}
	row := UploadRow{ID: "u1-T0", FileID: e.ID}
	if strings.Contains(reprintHTML(row), " disabled") {
		t.Error("button locked although nothing is uploading")
	}
	TheUpload.Begin("b.gcode")
	if !strings.Contains(reprintHTML(row), " disabled") {
		t.Error("button not locked during an upload")
	}
	TheUpload.End()
	if strings.Contains(reprintHTML(row), " disabled") {
		t.Error("button still locked after the upload")
	}
}

func TestProgressBar(t *testing.T) {
	withFreshUpload(t)
	if TheUpload.HTML() != "" {
		t.Error("bar shown without an upload")
	}
	TheUpload.Begin(`<b>x.gcode`)
	TheUpload.Phase(phasePreparing)
	if h := TheUpload.HTML(); !strings.Contains(h, "preparing G-code") || strings.Contains(h, "<b>x") {
		t.Errorf("html = %s", h)
	}
	TheUpload.Sending(0, 4<<20)
	TheUpload.sendStart = time.Now().Add(-60 * time.Second)
	TheUpload.Sending(1<<20, 4<<20)
	h := TheUpload.HTML()
	for _, want := range []string{"25 %", "1.0 MB of 4.0 MB", "3 min 00 s left", "width:25.0%"} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q in %s", want, h)
		}
	}
	TheUpload.End()
	if TheUpload.HTML() != "" {
		t.Error("bar still shown")
	}
}

// A print is only sent to a printer that is not working on a job.
func TestNoPrintWhilePrinting(t *testing.T) {
	withCacheDir(t)
	for _, c := range []struct {
		code   int
		body   string
		reject bool
		busy   bool
	}{
		{200, `{"status":"RUNNING","fileName":"a.gcode"}`, true, true},
		{200, `{"status":"PAUSED","fileName":"a.gcode"}`, true, true},
		{200, `{"status":"IDLE"}`, false, false},
		{200, `{}`, true, false},
		{401, ``, true, false},
	} {
		sent := int32(0)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				atomic.AddInt32(&sent, 1)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(c.code)
			w.Write([]byte(c.body))
		}))
		hc := &HTTPConnector{printer: &Printer{IP: "printer", Token: "t"}}
		hc.client = req.C().SetDial(func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		})
		if !c.reject {
			if err := hc.refuseWhilePrinting(); err != nil {
				t.Errorf("%s: %v", c.body, err)
			}
			srv.Close()
			continue
		}
		p := NewPayload(strings.NewReader("G1\n"), "b.gcode", 3)
		p.Print = true
		err := hc.Upload(p)
		if err == nil || errors.Is(err, errPrinting) != c.busy {
			t.Errorf("%d %s: err = %v", c.code, c.body, err)
		}
		if n := atomic.LoadInt32(&sent); n != 0 || p.Uploaded {
			t.Errorf("%s: %d requests sent to the printer", c.body, n)
		}
		if !shouldStore(err, p) {
			t.Errorf("%s: an Orca print would be lost", c.body)
		}
		srv.Close()
	}
}
