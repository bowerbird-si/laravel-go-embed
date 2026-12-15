// Ported from embed/embed 4.8.1 (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa

package embed

import (
	"net/netip"
	"strconv"
	"strings"
)

// blockedIPv4Prefixes matches every non-public IPv4 network in RFC 6890 and
// embed/embed's IpClassifier::IPV4_NETWORKS.
var blockedIPv4Prefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),          // "This" network (RFC 1122)
	netip.MustParsePrefix("10.0.0.0/8"),         // Private-Use (RFC 1918)
	netip.MustParsePrefix("100.64.0.0/10"),      // Shared Address Space / CGNAT (RFC 6598)
	netip.MustParsePrefix("127.0.0.0/8"),        // Loopback (RFC 1122)
	netip.MustParsePrefix("169.254.0.0/16"),     // Link-Local (RFC 3927)
	netip.MustParsePrefix("172.16.0.0/12"),      // Private-Use (RFC 1918)
	netip.MustParsePrefix("192.0.0.0/24"),       // IETF Protocol Assignments (RFC 6890)
	netip.MustParsePrefix("192.0.2.0/24"),       // TEST-NET-1 (RFC 5737)
	netip.MustParsePrefix("192.88.99.0/24"),     // 6to4 Relay Anycast (deprecated, RFC 7526)
	netip.MustParsePrefix("192.168.0.0/16"),     // Private-Use (RFC 1918)
	netip.MustParsePrefix("198.18.0.0/15"),      // Benchmarking (RFC 2544)
	netip.MustParsePrefix("198.51.100.0/24"),    // TEST-NET-2 (RFC 5737)
	netip.MustParsePrefix("203.0.113.0/24"),     // TEST-NET-3 (RFC 5737)
	netip.MustParsePrefix("224.0.0.0/4"),        // Multicast (RFC 5771)
	netip.MustParsePrefix("240.0.0.0/4"),        // Reserved (RFC 1112)
	netip.MustParsePrefix("255.255.255.255/32"), // Limited Broadcast
}

// blockedIPv6Prefixes matches non-public IPv6 networks from RFC 6890 and
// embed/embed's IpClassifier::IPV6_NETWORKS (including transition prefixes).
var blockedIPv6Prefixes = []netip.Prefix{
	netip.MustParsePrefix("::/128"),         // Unspecified
	netip.MustParsePrefix("::1/128"),        // Loopback
	netip.MustParsePrefix("100::/64"),       // Discard-Only (RFC 6666)
	netip.MustParsePrefix("2001::/23"),      // IETF Protocol Assignments + Teredo (2001::/32)
	netip.MustParsePrefix("2001:db8::/32"),  // Documentation (RFC 3849)
	netip.MustParsePrefix("64:ff9b::/96"),   // NAT64 well-known (RFC 6052)
	netip.MustParsePrefix("64:ff9b:1::/48"), // NAT64 local-use (RFC 8215)
	netip.MustParsePrefix("2002::/16"),      // 6to4 (RFC 3056)
	netip.MustParsePrefix("fc00::/7"),       // Unique Local Address (RFC 4193)
	netip.MustParsePrefix("fe80::/10"),      // Link-Local Unicast
	netip.MustParsePrefix("fec0::/10"),      // Deprecated Site-Local
	netip.MustParsePrefix("ff00::/8"),       // Multicast
}

// IsBlockedIP reports whether ip is invalid, scoped (has a non-empty IPv6 zone),
// or belongs to any non-public, loopback, private, link-local, CGNAT, multicast,
// unspecified, transition, or reserved range. IPv4-mapped IPv6, NAT64, 6to4, and
// deprecated IPv4-compatible IPv6 addresses are inspected as both transition
// prefixes and their embedded IPv4 addresses.
//
// PHP equivalent: !Embed\Http\IpClassifier::isPublic().
func IsBlockedIP(ip netip.Addr) bool {
	if !ip.IsValid() || ip.Zone() != "" {
		return true
	}
	if ip.Is4() {
		return isBlockedIPv4(ip)
	}
	if ip.Is4In6() {
		return isBlockedIPv4(ip.Unmap())
	}
	// Check embedded IPv4 forms (NAT64 64:ff9b::/96, 6to4 2002::/16, deprecated ::/96).
	if emb, ok := embeddedIPv4(ip); ok {
		if isBlockedIPv4(emb) {
			return true
		}
	}
	if ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() {
		return true
	}
	for _, p := range blockedIPv6Prefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// IsPublicIP reports whether ip is a globally routable public IP address.
//
// PHP equivalent: Embed\Http\IpClassifier::isPublic().
func IsPublicIP(ip netip.Addr) bool {
	return !IsBlockedIP(ip)
}

func isBlockedIPv4(ip netip.Addr) bool {
	if !ip.IsValid() || !ip.Is4() {
		return true
	}
	for _, p := range blockedIPv4Prefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func embeddedIPv4(ip netip.Addr) (netip.Addr, bool) {
	if !ip.Is6() {
		return netip.Addr{}, false
	}
	b := ip.As16()
	// ::ffff:0:0/96
	if b[0] == 0 && b[1] == 0 && b[2] == 0 && b[3] == 0 &&
		b[4] == 0 && b[5] == 0 && b[6] == 0 && b[7] == 0 &&
		b[8] == 0 && b[9] == 0 && b[10] == 0xff && b[11] == 0xff {
		return netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]}), true
	}
	// 64:ff9b::/96 (NAT64 well-known)
	if b[0] == 0x00 && b[1] == 0x64 && b[2] == 0xff && b[3] == 0x9b &&
		b[4] == 0 && b[5] == 0 && b[6] == 0 && b[7] == 0 &&
		b[8] == 0 && b[9] == 0 && b[10] == 0 && b[11] == 0 {
		return netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]}), true
	}
	// 2002::/16 (6to4)
	if b[0] == 0x20 && b[1] == 0x02 {
		return netip.AddrFrom4([4]byte{b[2], b[3], b[4], b[5]}), true
	}
	// Deprecated IPv4-compatible ::/96 (excluding :: and ::1 which are caught by blockedIPv6Prefixes)
	if b[0] == 0 && b[1] == 0 && b[2] == 0 && b[3] == 0 &&
		b[4] == 0 && b[5] == 0 && b[6] == 0 && b[7] == 0 &&
		b[8] == 0 && b[9] == 0 && b[10] == 0 && b[11] == 0 {
		return netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]}), true
	}
	return netip.Addr{}, false
}

// CanonicalIP parses an IPv4 or IPv6 literal (including bracketed IPv6 and
// glibc inet_aton alternative spellings such as hex 0x7f000001, octal 0177.0.0.1,
// or shortened 1–3 component IPv4 forms such as 127.1 or 2130706433).
// Returns (addr, true) if value is an IP literal, or (zero, false) for hostnames.
//
// PHP equivalent: Embed\Http\IpClassifier::canonical().
func CanonicalIP(value string) (netip.Addr, bool) {
	v := unwrapBrackets(value)
	if v == "" {
		return netip.Addr{}, false
	}
	if addr, err := netip.ParseAddr(v); err == nil {
		return addr, true
	}
	if addr, ok := parseInetAton(v); ok {
		return addr, true
	}
	return netip.Addr{}, false
}

// IPEquals reports whether two IP addresses represent the same endpoint,
// treating IPv4 and its IPv4-mapped IPv6 form as equal.
//
// PHP equivalent: Embed\Http\IpClassifier::equals().
func IPEquals(a, b netip.Addr) bool {
	if !a.IsValid() || !b.IsValid() {
		return false
	}
	if a.Zone() != b.Zone() {
		return false
	}
	return a.Unmap() == b.Unmap()
}

func unwrapBrackets(s string) string {
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		return s[1 : len(s)-1]
	}
	return s
}

// parseInetAton parses legacy inet_aton spellings (hex, octal, shortened 1..4 part IPv4).
func parseInetAton(host string) (netip.Addr, bool) {
	parts := strings.Split(host, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return netip.Addr{}, false
	}
	nums := make([]uint64, len(parts))
	for i, part := range parts {
		n, ok := parseAtonPart(part)
		if !ok {
			return netip.Addr{}, false
		}
		nums[i] = n
	}

	var b [4]byte
	switch len(parts) {
	case 1:
		if nums[0] > 0xFFFFFFFF {
			return netip.Addr{}, false
		}
		v := nums[0]
		b = [4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
	case 2:
		if nums[0] > 0xFF || nums[1] > 0xFFFFFF {
			return netip.Addr{}, false
		}
		v := nums[1]
		b = [4]byte{byte(nums[0]), byte(v >> 16), byte(v >> 8), byte(v)}
	case 3:
		if nums[0] > 0xFF || nums[1] > 0xFF || nums[2] > 0xFFFF {
			return netip.Addr{}, false
		}
		v := nums[2]
		b = [4]byte{byte(nums[0]), byte(nums[1]), byte(v >> 8), byte(v)}
	case 4:
		if nums[0] > 0xFF || nums[1] > 0xFF || nums[2] > 0xFF || nums[3] > 0xFF {
			return netip.Addr{}, false
		}
		b = [4]byte{byte(nums[0]), byte(nums[1]), byte(nums[2]), byte(nums[3])}
	}
	return netip.AddrFrom4(b), true
}

func parseAtonPart(part string) (uint64, bool) {
	if part == "" {
		return 0, false
	}
	if len(part) >= 2 && (part[0] == '0' && (part[1] == 'x' || part[1] == 'X')) {
		hexPart := part[2:]
		if hexPart == "" || len(hexPart) > 8 {
			return 0, false
		}
		v, err := strconv.ParseUint(hexPart, 16, 64)
		if err != nil {
			return 0, false
		}
		return v, true
	}
	if len(part) > 1 && part[0] == '0' {
		if len(part) > 11 {
			return 0, false
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '7' {
				return 0, false
			}
		}
		v, err := strconv.ParseUint(part, 8, 64)
		if err != nil {
			return 0, false
		}
		return v, true
	}
	if len(part) > 10 || !isAllASCIIDigits(part) {
		return 0, false
	}
	v, err := strconv.ParseUint(part, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}
