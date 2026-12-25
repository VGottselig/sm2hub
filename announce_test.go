package main

import (
	"regexp"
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
	for _, want := range []string{"path=/", "uuid=", "model=sm2uploader", "version="} {
		if !strings.Contains(txt, want) {
			t.Errorf("TXT %q misses %q", txt, want)
		}
	}
}

// Home Assistant keys the discovered OctoPrint by its uuid: stable per name.
func TestMDNSUUID(t *testing.T) {
	a, b := mdnsUUID("sm2uploader (A350)"), mdnsUUID("sm2uploader (A350)")
	if a != b || a == mdnsUUID("other") {
		t.Errorf("uuid not stable per name: %s %s", a, b)
	}
	if ok, _ := regexp.MatchString(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, a); !ok {
		t.Errorf("not a UUID: %s", a)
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
