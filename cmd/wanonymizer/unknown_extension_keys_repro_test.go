package main

import "testing"

// M-007 F-07, F-09 (constitution: never silent; risk: a pack misses a
// key, P×I 9; Out of scope: Bookings 3.x keys without public code): a
// Memberships or Bookings meta key that R-010 does not name, such as a
// later version's team member's name or the attendance value of a
// booking, is a key without a rule: the sweep reads it with its name
// hints, so a full name is replaced, the report lists it, and --strict
// removes its row.
func TestUnknownMembershipsAndBookingsKeysAreKeysWithoutARule(t *testing.T) {
	woo := readTestdata(t, wooFixture+".sql")
	in := []byte("SET NAMES utf8mb4;\n" +
		createTableOf(t, woo, "wp_postmeta") +
		"INSERT INTO `wp_postmeta` VALUES (1,130,'_wc_booking_team_member_full_name','Ada Rcnry')," +
		"(2,120,'_wc_memberships_member_full_name','Bea Rcnry'),(3,130,'_booking_attendance_status','attended');\n")
	assertKeysWithoutRule(t, in, map[string][]string{
		"wp_postmeta": {"_wc_booking_team_member_full_name", "_wc_memberships_member_full_name", "_booking_attendance_status"},
	}, []string{"Ada Rcnry", "Bea Rcnry"})
}
