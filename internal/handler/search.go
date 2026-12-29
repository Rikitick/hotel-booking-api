package handler

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

var decimalFilter = regexp.MustCompile(`^[0-9]{1,8}([.][0-9]{1,2})?$`)

func parseSearch(raw string) (model.SearchFilter, error) {
	f := model.SearchFilter{MinRating: "0", MaxRating: "5"}
	q, err := url.ParseQuery(raw)
	if err != nil {
		return f, service.ErrInvalidInput
	}
	for key, values := range q {
		v := strings.TrimSpace(values[0])
		if len(values) != 1 || v == "" || !utf8.ValidString(v) || strings.ContainsRune(v, 0) || utf8.RuneCountInString(v) > 256 {
			return f, service.ErrInvalidInput
		}
		switch key {
		case "name":
			f.Name = v
		case "city":
			f.City = v
		case "min_rating":
			f.MinRating = v
		case "max_rating":
			f.MaxRating = v
		case "max_price":
			f.MaxPrice = v
		default:
			return f, service.ErrInvalidInput
		}
	}
	if !decimalFilter.MatchString(f.MinRating) || !decimalFilter.MatchString(f.MaxRating) ||
		(f.MaxPrice != "" && !decimalFilter.MatchString(f.MaxPrice)) {
		return f, service.ErrInvalidInput
	}
	low, _ := strconv.ParseFloat(f.MinRating, 64)
	high, _ := strconv.ParseFloat(f.MaxRating, 64)
	if high > 5 || low > high {
		return f, service.ErrInvalidInput
	}
	return f, nil
}

func SearchHotels(s *service.SearchService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := parseSearch(r.URL.RawQuery)
		if err != nil {
			handleError(w, err)
			return
		}
		data, state, err := s.Search(r.Context(), f)
		if err != nil {
			handleError(w, err)
			return
		}
		w.Header().Set("X-Cache", state)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}
}
