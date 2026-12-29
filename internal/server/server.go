package server

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Rikitick/hotel-booking-api/internal/handler"
	"github.com/Rikitick/hotel-booking-api/internal/repository"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(addr string, pool *pgxpool.Pool) *Server {
	return NewServerWithCache(addr, pool, nil)
}

func NewServerWithCache(addr string, pool *pgxpool.Pool, cache *redis.Client) *Server {
	mux := http.NewServeMux()

	// Health
	healthHandler := handler.NewHealthHandler(pool)

	mux.HandleFunc("GET /api/v1/health", healthHandler.Check)

	// Hotels
	hotelRepository := repository.NewHotelRepository(pool)
	search := service.NewSearchService(hotelRepository, cache)
	mux.HandleFunc("GET /api/v1/hotels/search", handler.SearchHotels(search))

	hotelService := service.NewHotelService(hotelRepository)
	hotelHandler := handler.NewHotelHandler(hotelService)

	mux.HandleFunc("POST /api/v1/hotels", handler.Admin(hotelHandler.Create))
	mux.HandleFunc("GET /api/v1/hotels", hotelHandler.GetAll)
	mux.HandleFunc("GET /api/v1/hotels/{id}", hotelHandler.GetByID)
	mux.HandleFunc("GET /api/v1/hotels/{id}/card", hotelHandler.Card)
	mux.HandleFunc("GET /api/v1/hotels/{id}/availability", hotelHandler.Availability)
	mux.HandleFunc("PATCH /api/v1/hotels/{id}", handler.Admin(hotelHandler.Update))
	mux.HandleFunc("DELETE /api/v1/hotels/{id}", handler.Admin(hotelHandler.Delete))

	// Room Types
	roomTypeRepository := repository.NewRoomTypeRepository(pool)
	roomTypeService := service.NewRoomTypeService(roomTypeRepository)
	roomTypeHandler := handler.NewRoomTypeHandler(roomTypeService)

	mux.HandleFunc("POST /api/v1/room-types", handler.Admin(roomTypeHandler.Create))
	mux.HandleFunc("GET /api/v1/room-types", roomTypeHandler.GetAll)
	mux.HandleFunc("GET /api/v1/room-types/{id}", roomTypeHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/room-types/{id}", handler.Admin(roomTypeHandler.Update))
	mux.HandleFunc("DELETE /api/v1/room-types/{id}", handler.Admin(roomTypeHandler.Delete))

	// Rooms
	roomRepository := repository.NewRoomRepository(pool)
	roomService := service.NewRoomService(roomRepository)
	roomHandler := handler.NewRoomHandler(roomService)

	mux.HandleFunc("POST /api/v1/rooms", handler.Admin(roomHandler.Create))
	mux.HandleFunc("GET /api/v1/rooms", roomHandler.GetAll)
	mux.HandleFunc("GET /api/v1/rooms/{id}", roomHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/rooms/{id}", handler.Admin(roomHandler.Update))
	mux.HandleFunc("DELETE /api/v1/rooms/{id}", handler.Admin(roomHandler.Delete))

	// Room Prices
	roomPriceRepository := repository.NewRoomPriceRepository(pool)
	roomPriceService := service.NewRoomPriceService(roomPriceRepository)
	roomPriceHandler := handler.NewRoomPriceHandler(roomPriceService)

	mux.HandleFunc("POST /api/v1/room-prices", handler.Admin(roomPriceHandler.Create))
	mux.HandleFunc("GET /api/v1/room-prices", roomPriceHandler.GetAll)
	mux.HandleFunc("GET /api/v1/room-prices/{id}", roomPriceHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/room-prices/{id}", handler.Admin(roomPriceHandler.Update))
	mux.HandleFunc("DELETE /api/v1/room-prices/{id}", handler.Admin(roomPriceHandler.Delete))

	// Users
	userRepository := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	mux.HandleFunc("POST /api/v1/users", userHandler.Create)
	mux.HandleFunc("GET /api/v1/users", userHandler.GetAll)
	mux.HandleFunc("GET /api/v1/users/{id}", userHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/users/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /api/v1/users/{id}", userHandler.Delete)

	// Bookings and booking rooms
	bookingRepository := repository.NewBookingRepository(pool)
	bookingService := service.NewBookingService(bookingRepository)
	bookings := handler.NewBookingHandler(bookingService)

	mux.HandleFunc("POST /api/v1/bookings", bookings.Create)
	mux.HandleFunc("GET /api/v1/bookings", bookings.List)
	mux.HandleFunc("GET /api/v1/bookings/{id}", bookings.Get)
	mux.HandleFunc("PATCH /api/v1/bookings/{id}", bookings.Update)
	mux.HandleFunc("DELETE /api/v1/bookings/{id}", bookings.Delete)
	mux.HandleFunc("GET /api/v1/bookings/{id}/rooms", bookings.Rooms)
	mux.HandleFunc("POST /api/v1/bookings/{id}/rooms", bookings.Rooms)
	mux.HandleFunc("GET /api/v1/bookings/{id}/rooms/{room_id}", bookings.Rooms)
	mux.HandleFunc("PATCH /api/v1/bookings/{id}/rooms/{room_id}", bookings.Rooms)
	mux.HandleFunc("DELETE /api/v1/bookings/{id}/rooms/{room_id}", bookings.Rooms)

	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}
}

func (s *Server) Run() error {
	return s.httpServer.ListenAndServe()
}
