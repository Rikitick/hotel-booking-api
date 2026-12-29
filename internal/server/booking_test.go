package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

func TestBookingHTTP(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration test")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("booking_test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	for _, name := range []string{"000001_init", "000003_catalog_events"} {
		sql, err := os.ReadFile("../../migrations/" + name + ".up.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatal(err)
		}
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO users(first_name,last_name,email,password_hash) VALUES ('Test','User','test@example.org','test');
		INSERT INTO hotels(name,city,address) VALUES ('A','X','A'),('B','X','B');
		INSERT INTO room_types(hotel_id,name,capacity) VALUES (1,'A',2),(2,'B',2);
		INSERT INTO rooms(room_type_id,number) VALUES (1,'101'),(1,'102'),(2,'201'),(1,'103');
		INSERT INTO room_prices(room_type_id,date,price) VALUES
			(1,'2030-01-01',100.10),(1,'2030-01-02',200.20),(1,'2030-01-03',80),
			(2,'2030-01-01',50),(2,'2030-01-02',50);`)
	if err != nil {
		t.Fatal(err)
	}
	h := NewServer(":0", pool).httpServer.Handler
	t.Setenv("ADMIN_TOKEN", "test-token")
	catalog := func(method, path, body, token, match string, expected int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if match != "" {
			r.Header.Set("If-Match", match)
		}
		h.ServeHTTP(w, r)
		if w.Code != expected {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, expected, w.Body)
		}
		return w
	}
	card := catalog("GET", "hotels/1/card", "", "", "", 200)
	if !strings.Contains(card.Body.String(), `"room_types":[{`) || !strings.Contains(card.Body.String(), `"address":"A"`) {
		t.Fatal(card.Body.String())
	}
	catalog("GET", "hotels/99/card", "", "", "", 404)
	catalog("GET", "hotels/1/availability?date=2030-02-30", "", "", "", 400)
	free := func(want int) {
		t.Helper()
		w := catalog("GET", "hotels/1/availability?date=2030-01-01&room_type_id=1", "", "", "", 200)
		var rows []struct {
			Count int    `json:"available_count"`
			Price string `json:"stay_price"`
		}
		if json.Unmarshal(w.Body.Bytes(), &rows) != nil || len(rows) != 1 || rows[0].Count != want || rows[0].Price != "100.10" {
			t.Fatal(w.Body.String())
		}
	}
	free(3)
	const auth = "test-token"
	const v1 = `"1"`
	catalog("PATCH", "hotels/1", `{"rating":4}`, "", v1, 403)
	catalog("PATCH", "hotels/1", `{"rating":4}`, auth, "", 428)
	for _, tc := range []struct{ target, body, unchanged string }{
		{"hotels/1", `{"rating":4}`, `"address":"A"`},
		{"room-types/1", `{"capacity":3}`, `"name":"A"`},
		{"rooms/1", `{"number":"101B"}`, `"room_type_id":1`},
		{"room-prices/1", `{"price":"100.10"}`, `"date":"2030-01-01"`},
	} {
		w := catalog("PATCH", tc.target, tc.body, auth, v1, 200)
		if w.Header().Get("ETag") != `"2"` || !strings.Contains(w.Body.String(), tc.unchanged) {
			t.Fatalf("unexpected partial update: %s", w.Body)
		}
		catalog("PATCH", tc.target, tc.body, auth, v1, 412)
		catalog("DELETE", tc.target, "", auth, v1, 412)
	}
	request := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/api/v1/bookings"+path, strings.NewReader(body))
		h.ServeHTTP(w, r)
		return w
	}
	check := func(code int, method, path, body string) string {
		t.Helper()
		w := request(method, path, body)
		if w.Code != code {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, code, w.Body)
		}
		return w.Body.String()
	}
	const create = `{"user_id":1,"hotel_id":1,"check_in":"2030-01-01","check_out":"2030-01-03","room_ids":[1,2]}`
	check(400, "POST", "", strings.Replace(create, "[1,2]", "[1,3]", 1))
	check(400, "POST", "", strings.Replace(create, "01-03", "01-05", 1))
	check(400, "POST", "", strings.Replace(create, "[1,2]", "[1,1]", 1))
	if strings.TrimSpace(check(200, "GET", "", "")) != "[]" {
		t.Fatal("failed create left a booking")
	}
	start := make(chan struct{})
	responses := make(chan *httptest.ResponseRecorder, 2)
	for _, body := range []string{create, strings.Replace(create, "[1,2]", "[2,1]", 1)} {
		go func(body string) {
			<-start
			responses <- request("POST", "", body)
		}(body)
	}
	close(start)
	a, b := <-responses, <-responses
	if a.Code != 201 {
		a, b = b, a
	}
	if a.Code != 201 || b.Code != 400 {
		t.Fatalf("concurrent responses: %d %s / %d %s", a.Code, a.Body, b.Code, b.Body)
	}
	var booking model.Booking
	if err := json.Unmarshal(a.Body.Bytes(), &booking); err != nil || booking.TotalPrice != "600.60" || len(booking.Rooms) != 2 {
		t.Fatalf("unexpected booking: %s", a.Body)
	}
	free(1)
	path := fmt.Sprintf("/%d", booking.ID)
	check(200, "GET", path+"/rooms/1", "")
	check(404, "GET", path+"/rooms/4", "")
	check(204, "DELETE", path+"/rooms/2", "")
	check(400, "DELETE", path+"/rooms/1", "")
	check(201, "POST", path+"/rooms", `{"room_id":2}`)
	check(200, "PATCH", path+"/rooms/2", `{"room_id":4}`)
	check(400, "PATCH", path, `{"check_out":"2030-01-05"}`)
	check(200, "PATCH", path, `{"check_out":"2030-01-02"}`)
	check(201, "POST", "", strings.Replace(create, "01-01", "01-02", 1))
	check(400, "PATCH", path, `{"check_out":"2030-01-03"}`)
	if !strings.Contains(check(200, "GET", path, ""), `"total_price":"200.20"`) {
		t.Fatal("failed edit changed the previous total")
	}
	check(200, "PATCH", path, `{"status":"cancelled"}`)
	free(3)
	check(200, "PATCH", path, `{"status":"cancelled"}`)
	var statuses string
	err = pool.QueryRow(ctx, `SELECT string_agg(payload->>'status', ',' ORDER BY id)
		FROM booking_outbox WHERE booking_id=$1 AND payload->>'email'='test@example.org'`, booking.ID).Scan(&statuses)
	if err != nil || statuses != "confirmed,cancelled" {
		t.Fatalf("wrong events %q: %v", statuses, err)
	}
	if !strings.Contains(check(200, "GET", "?user_id=1", ""), `"status":"cancelled"`) {
		t.Fatal("cancellation lost booking history")
	}
	check(201, "POST", "", strings.Replace(create, "01-03", "01-02", 1))
	check(204, "DELETE", path, "")
	check(404, "GET", path, "")
}
