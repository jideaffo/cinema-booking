package booking

import "sync"

type ConcurrentStore struct {
	bookings map[string]Booking
	sync.RWMutex
}

func NewConcurrentStore() *ConcurrentStore {
	return &ConcurrentStore{
		bookings: map[string]Booking{},
	}
}

/*
For the map, key is string, value is Struct. We are using the SeatID of the struct as 
the key. The key: b.SeatID, acts as the unique identifier(like a locker number). 
The Value: b is the Booking object itself. (the content of the locker)
s.bookings[b.SeatID]= b : If the seat didnt exist in the map, it creates a new entry.
*/
func (s *ConcurrentStore) Book(b Booking)error{
   s.Lock()
   defer s.Lock()

   if _, exists := s.bookings[b.SeatID]; exists {
	return  ErrSeatAlreadyBooked
   }

   s.bookings[b.SeatID]= b
   return  nil
}

func (s *ConcurrentStore) ListBookings(movieID string) []Booking {
	s.RLock()
	defer s.RUnlock()

	var result []Booking
	for _, b := range s.bookings{
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}