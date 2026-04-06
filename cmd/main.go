package main

import (
	"log"
	"net/http"

	"github.com/jideaffo/cinema-booking/internal/booking"
	"github.com/jideaffo/cinema-booking/internal/utils"
	"github.com/redis/go-redis/v9"
)

func main(){
	mux := http.NewServeMux()
    
	mux.HandleFunc("GET /movies", listMovies)

	mux.Handle("GET /", http.FileServer(http.Dir("static")))

	store:= booking.NewRedisStore(redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	}))
	svc:= booking.NewService(store)

	bookingHandler := booking.NewHandler(svc)

	mux.HandleFunc("GET /movies/{movieID}/seat", bookingHandler.ListSeats)
	mux.HandleFunc("POST /movies/{movieID}/seats/{seatID}/hold", bookingHandler.HoldSeat)

	mux.HandleFunc("PUT /sessions/{sessionID}/confirm", bookingHandler.ConfirmSession)
	mux.HandleFunc("DELETE /sessions/{sessionID}", bookingHandler.ReleaseSession)


	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

var movies = []movieResponse {
	{ID: "inception", Title: "Inception", Rows:5, SeatsPerRow: 8},
	{ID: "dune", Title: "Dune", Rows: 4, SeatsPerRow: 6},
}

type movieResponse struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Rows int `json:"rows"`
	SeatsPerRow int `json:"seats_per_row"`
}

func listMovies(w http.ResponseWriter, r *http.Request){
	utils.WriteJSON(w, http.StatusOK, movies)
}

/*
func WriteJSON(w http.ResponseWriter, status int, v any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
*/