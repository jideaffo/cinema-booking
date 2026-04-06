package booking

import (
	"sync"
	"sync/atomic"
	"testing"

	//"github.com/jideaffo/cinema-booking/internal/booking"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	//"github.com/jideaffo/cinema-booking/internal/booking"
	"golang.org/x/sys/windows/svc"
)

func TestConcurrentBooking_ExactlyOneWins(t *testing.T) {
	//store:= NewMemoryStore()
	//svc := NewService(store) 
	// The error is because, we have changed the BookingStore interface methods
	//store:=booking.NewRedisStore()
	store := booking.NewRedisStore(&redis.Options{
		Addr: "localhost:6379",
	})
	//svc:=booking.NewService(store)
	//svc := booking.NewService(store)
	svc := booking.NewService(store)

	const numGoroutines = 100_000 //100k users trying to book a seat at the same time

	var (
		successes atomic.Int64
		failures atomic.Int64
		wg sync.WaitGroup

	)
    
	wg.Add(numGoroutines)
	for i:= range numGoroutines {
		go func(userNum int){
			defer wg.Done()
			_, err:= svc.Book(Booking{
				MovieID: "screen-1",
				SeatID: "A1",
				UserID: string(uuid.New().String()),
				//UserID: uuid.New().String(),
			})
			if err == nil {
				successes.Add(1)
			}else {
				failures.Add(1)
			}
		}(i)
	}
	wg.Wait()

	if got := successes.Load(); got != 1 {
		t.Errorf("expected exactly 1 success, got %d", got)
	}
	if got := failures.Load(); got != int64(numGoroutines-1){
		t.Errorf("expected %d failures, got %d", numGoroutines-1, got)
	}
}