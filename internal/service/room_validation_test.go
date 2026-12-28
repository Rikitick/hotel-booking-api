package service

import (
	"strings"
	"testing"
)

func TestRoomInput(t *testing.T) {
	if !validRoomNumber("101А") || validRoomNumber(" ") || validRoomNumber(strings.Repeat("Б", 21)) {
		t.Error("room number validation failed")
	}
	if !validRoomPriceDate("2028-02-29") || validRoomPriceDate("2027-02-29") || validRoomPriceDate("0000-01-01") {
		t.Error("date validation failed")
	}
	for price, want := range map[string]bool{
		"0": true, "99999999.99": true, "-1": false, "1.001": false, "100000000": false, "": false,
	} {
		if roomPricePattern.MatchString(price) != want {
			t.Errorf("unexpected validation result for %q", price)
		}
	}
}
