package main

import (
	"strings"
	"testing"
)

func TestSkipIface(t *testing.T) {
	for name, skip := range map[string]bool{"ens18": false, "eth0": false, "wlan0": false, "docker0": true,
		"br-035ed99579e0": true, "veth3d74141": true, "ztiv5ac52b": true, "wpan0": true, "lo": true} {
		if skipIface(name) != skip {
			t.Errorf("%s: skip = %v", name, !skip)
		}
	}
}

func TestMDNSTXT(t *testing.T) {
	txt := strings.Join(mdnsTXT(), " ")
	for _, want := range []string{"path=/", "model=sm2uploader", "version="} {
		if !strings.Contains(txt, want) {
			t.Errorf("TXT %q misses %q", txt, want)
		}
	}
}

func TestAnnounceOffWithoutName(t *testing.T) {
	MDNSName = ""
	stop, err := announceOctoPrint("0.0.0.0:8844")
	if err != nil || stop == nil {
		t.Fatal(err)
	}
	stop()
}
