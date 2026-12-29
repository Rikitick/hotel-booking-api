package handler

import "testing"

func TestSearchParams(t *testing.T) {
	f, err := parseSearch("city=New+York&name=Grand&min_rating=0&max_rating=4.75&max_price=0")
	if err != nil || f.City != "New York" || f.MaxPrice != "0" {
		t.Fatalf("unexpected filter: %+v %v", f, err)
	}
	for _, raw := range []string{
		"min_rating=4&max_rating=3", "max_rating=5.1", "max_price=-1", "min_rating=-1",
		"max_price=NaN", "city=", "name=a&name=b", "description=park", "city=%00", "check_in=2030-01-01",
	} {
		if _, err := parseSearch(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}
