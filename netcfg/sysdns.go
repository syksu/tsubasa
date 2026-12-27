// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package netcfg

import (
	"net/netip"
	"strings"
)

// SystemResolvers is the resolvers the machine was
// given for the interface its traffic leaves by: its own network's, which
// answer as for a client there. IPv4, and none that only this machine can
// reach. Nil where they cannot be read.

// usableResolvers keeps the IPv4 addresses of list that another host could
// be, each once.
func usableResolvers(list []string) []netip.Addr {
	var out []netip.Addr
	seen := map[netip.Addr]bool{}
	for _, s := range list {
		s, _, _ = strings.Cut(strings.TrimSpace(s), "%") // a zone
		a, err := netip.ParseAddr(s)
		if err != nil || !a.Is4() || a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() || seen[a] {
			continue
		}
		seen[a] = true
		out = append(out, a)
	}
	return out
}

// resolvectlServers is the servers `resolvectl dns LINK` prints:
// "Link 2 (eth0): 192.0.2.1 2001:db8::1".
func resolvectlServers(out string) []string {
	var servers []string
	for _, line := range strings.Split(out, "\n") {
		if _, rest, ok := strings.Cut(line, "):"); ok {
			servers = append(servers, strings.Fields(rest)...)
		}
	}
	return servers
}
