package replace

import "net/netip"

// The one address of 240.0.0.0/4 that computers use: it reaches all others in
// a network.
var broadcast = netip.AddrFrom4([4]byte{255, 255, 255, 255})

// IP replaces an IP address with one that no real computer uses: in
// 240.0.0.0/4, or in 2001:db8::/32 for IPv6. Each way to write an address
// gives the same one. Text that is no IP address becomes empty.
//
// An IPv4 address inside IPv6, such as ::ffff:203.0.113.7, counts as IPv6. A
// zone, such as %eth0, goes away. But fe80::1%eth0 and fe80::1%eth1 can be two
// computers, so they get two addresses.
func (r *Replacer) IP(value string, limit int) (string, error) {
	address, err := netip.ParseAddr(value)
	if err != nil {
		return "", nil
	}
	value = address.String()
	original := short(r.hash('v', value, fold))
	from := r.source('i', value)
	for range 50 { // More than 5 only with many millions of IPv4 addresses.
		made := from.address(address.Is4())
		text := made.String()
		if limit > 0 && len(text) > limit {
			break
		}
		if made != address.WithZone("") && made != broadcast && r.give(text, original) {
			return text, nil
		}
	}
	return "", errNoRoom
}

func (s *source) address(v4 bool) netip.Addr {
	if v4 {
		return netip.AddrFrom4([4]byte{240 + s.next()%16, s.next(), s.next(), s.next()})
	}
	made := [16]byte{0x20, 0x01, 0x0d, 0xb8}
	for i := 4; i < len(made); i++ {
		made[i] = s.next()
	}
	return netip.AddrFrom16(made)
}
