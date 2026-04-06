package booking

import "context"

type Service struct {
	store BookingStore
}

/* contructor. We create a new service by INJECTING the store, BookingStore. 
As long as BookingStore implements the interface
May be you also want to pass a Logger or any other dependency to the service Layer.

type Service struct {
   store BookingStore
   logger Logger
}
*/
func NewService(store BookingStore) *Service {
	return &Service{store}
}

func (s *Service) Book (b Booking)(Booking, error) {
	return s.store.Book(b)
}

func (s *Service) ListBookings (movieID string)[]Booking{
	return s.store.ListBookings(movieID)
}

/*
The additional features has to be added at the service level as well (hold, Release, Confirm)
Which the BookStore interface has and the RedisStore implements. Handler Also implements them
(perhaps with a different name, and it calls this methods.). The names of the functions at the service
 and Handler level can be different. Only the methods at the store level has to match the methods on the
interface. 
-handler(ListSeats)->Service(ListBookings) -> RedisStore(ListBookings)
-handler(HoldSeat) -> Service(Book) -> RedisStore(Book)
-handler(ConfirmSession) -> Service(ConfirmSeat) -> RedisStore(Confirm)
//-handler(HoldSeat) ->Service (ReleaseSeat) -> RedisStore (Release)
-handler(ReleaseSession) -> Service (ReleaseSeat) -> RedisStore(Release)


FLOW: 
FE access the URL path, ->the Handler function is called-> The handler fucntion calls 
the Methods through The service ->-> The storage method is Called
*/
func (s *Service)ConfirmSeat(ctx context.Context, sessionID string, userID string)(Booking, error){
	return s.store.Confirm(ctx, sessionID, userID)
}

func (s *Service)ReleaseSeat(ctx context.Context, sessionID string, userID string)error {
	return s.store.Release(ctx, sessionID, userID)
}