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
	"github.com/redis/go-redis/v9"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

func TestHotelSearchHTTP(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("hotel_search_test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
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
	for _, name := range []string{"000001_init", "000002_search", "000003_catalog_events"} {
		sql, err := os.ReadFile("../../migrations/" + name + ".up.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatal(err)
		}
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO hotels(name,city,address,description,rating) VALUES
		('Grand Hotel','Ekaterinburg','A','Тихий парк рядом',4.5),
		('Sky','Omsk','B','Вид на реку',3), ('New','Tula','C',NULL,5);
		INSERT INTO room_types(hotel_id,name,capacity) VALUES (1,'A',2),(2,'B',2),(1,'Empty',1);
		INSERT INTO rooms(room_type_id,number) VALUES (1,'101'),(2,'201');
		INSERT INTO room_prices(room_type_id,date,price) VALUES
		(1,'2030-01-01',4000),(1,'2030-01-02',3000),(2,'2030-01-01',5000),(3,'2030-01-01',1);`)
	if err != nil {
		t.Fatal(err)
	}
	var cache *redis.Client
	if raw := os.Getenv("TEST_REDIS_URL"); raw != "" {
		opts, err := redis.ParseURL(raw)
		if err != nil {
			t.Fatal("invalid TEST_REDIS_URL")
		}
		cache = redis.NewClient(opts)
		defer cache.Close()
	}
	h := NewServerWithCache(":0", pool, cache).httpServer.Handler
	check := func(query string, count int, state string) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/hotels/search?"+query, nil))
		var list []model.SearchHotel
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &list) != nil || list == nil || len(list) != count {
			t.Fatalf("%s: %d %s", query, w.Code, w.Body)
		}
		if count == 1 && (list[0].ID != 1 || list[0].CheapestPrice == nil || *list[0].CheapestPrice != "3000.00") {
			t.Fatal(w.Body.String())
		}
		if cache != nil && state != "" && w.Header().Get("X-Cache") != state {
			t.Fatalf("expected %s, got %s", state, w.Header().Get("X-Cache"))
		}
	}
	check("", 3, "")
	check("name=Grand+Hotell", 1, "")
	check("city=Ekaterinbrg", 1, "")
	check("city=Omsk&max_price=3000", 0, "")
	check("max_price=2999.99", 0, "")
	check("max_price=3000", 1, "")
	check("min_rating=4.5&max_rating=4.5", 1, "")
	query := "name=Grand+Hotell&city=Ekaterinbrg&max_price=3000&min_rating=4"
	check(query, 1, "MISS")
	check(query, 1, "HIT")
	check(strings.Replace(query, "min_rating=4", "min_rating=5", 1), 0, "")
	if _, err := pool.Exec(ctx, "UPDATE room_prices SET price=3500 WHERE price=3000"); err != nil {
		t.Fatal(err)
	}
	check(query, 0, "MISS")
}
