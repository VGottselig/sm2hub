package main

// mDNS announcement as OctoPrint: programs that search the network for OctoPrint
// (_octoprint._tcp, like OctoPrint's discovery plugin) find sm2hub there.
// TXT: path=/, api version and uuid like OctoPrint, plus model=sm2uploader and
// version, so a client can tell it apart (no API key needed). Home Assistant's
// OctoPrint discovery needs the uuid. The model keeps the former project name:
// clients (PCB Mini Factory) recognize the service by it.
//
// Multicast has to reach the LAN: in Docker that means network_mode: host. The
// announcement goes only to the LAN interfaces -- Docker bridges, veth pairs and
// VPN tunnels are left out, otherwise clients would get container addresses.
import (
	"crypto/sha1"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"

	"github.com/grandcat/zeroconf"
)

// MDNSName is the instance name ("" = no announcement); MDNSInterfaces optionally
// names the interfaces (comma separated) instead of picking them automatically.
var (
	MDNSName       string
	MDNSInterfaces string
)

const mdnsService = "_octoprint._tcp"

// mdnsHost is the host name in the SRV record (sm2hub.local); its A records
// are the LAN addresses of this machine.
const mdnsHost = "sm2hub"

// skipIface: interfaces that are not the LAN.
func skipIface(name string) bool {
	for _, p := range []string{"docker", "br-", "veth", "virbr", "zt", "tun", "tap", "wg", "tailscale", "wpan", "lo"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// mdnsInterfaces picks the interfaces and their IPv4 addresses.
func mdnsInterfaces(only string) ([]net.Interface, []string, error) {
	want := map[string]bool{}
	for _, n := range strings.Split(only, ",") {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	all, err := net.Interfaces()
	if err != nil {
		return nil, nil, err
	}
	var ifaces []net.Interface
	var ips []string
	for _, ifc := range all {
		if len(want) > 0 {
			if !want[ifc.Name] {
				continue
			}
		} else if skipIface(ifc.Name) {
			continue
		}
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagMulticast == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		// only the primary address: a secondary one (e.g. an extra DHCP lease next to
		// the static address) would give clients two answers
		var v4 []string
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
				v4 = append(v4, ipn.IP.String())
				break
			}
		}
		if len(v4) == 0 {
			continue
		}
		ifaces = append(ifaces, ifc)
		ips = append(ips, v4...)
	}
	if len(ifaces) == 0 {
		return nil, nil, fmt.Errorf("no LAN interface with an IPv4 address (container without network_mode: host?)")
	}
	return ifaces, ips, nil
}

// mdnsTXT is the TXT record.
func mdnsTXT() []string {
	return []string{"path=/", "api=0.1", "uuid=" + mdnsUUID(MDNSName), "model=sm2uploader", "version=" + Version}
}

// mdnsUUID is a stable UUID (version 5 layout) derived from the instance name, so
// the same instance keeps its uuid across restarts. The seed keeps the former
// project name, so the rename did not change any uuid.
func mdnsUUID(name string) string {
	h := sha1.Sum([]byte("sm2uploader/mdns/" + name))
	h[6] = h[6]&0x0f | 0x50
	h[8] = h[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", h[0:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

// announceOctoPrint registers the service; the returned function withdraws it.
func announceOctoPrint(listenAddr string) (func(), error) {
	if MDNSName == "" {
		return func() {}, nil
	}
	_, portStr, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, err
	}
	ifaces, ips, err := mdnsInterfaces(MDNSInterfaces)
	if err != nil {
		return nil, err
	}
	srv, err := zeroconf.RegisterProxy(MDNSName, mdnsService, "local.", port, mdnsHost, ips, mdnsTXT(), ifaces)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(ifaces))
	for i, ifc := range ifaces {
		names[i] = ifc.Name
	}
	log.Printf("Announced as OctoPrint via mDNS: %q (%s, %s.local:%d, %s on %s)",
		MDNSName, mdnsService, mdnsHost, port, strings.Join(ips, " "), strings.Join(names, " "))
	return srv.Shutdown, nil
}
