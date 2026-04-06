# cinema-booking
Cinema seat Booking project
# Building a CONCURRENT Cinema Booking System : No two users can book the same seat for a Movie.

## Dependency Injection
domain.go==> 
type Booking struct{} represents a confirmed seat-reservation
type BookingStore inteface {}. The BookingStore interface is what we are using to manage dependency injection. We are going to create multiple implementations of this same store. i.e MemoryStore, RedisStore, ConcurrentStore.
All the different stores are going to implement this interface.

## WORK FLOW FOR TESTING (WITHOUT API SERVER)
we have just three files under booking: domain.go, service.go and service_test.go
1. We define the store struct type. create a constructor for the type. 
2. implement the inteface i.e Book and listBookings methods on the type
3. plug the constructor of the type in the test and pass it to the service

service.go==>
This is where we do the DEPENDENCY INJECTION. In this case, our store, the interface. We use the interface AND any type of storage that implements it works.
/* contructor: We create a new service by INJECTING the store, BookingStore. It means a store is a field in the Service struct. So we can access the store through the service. You can also Pass a Logger or any other Dependencies to the Service. It is as simple as adding the field to the Service struct.
As long as BookingStore implements the interface
May be you also want to pass a Logger or any other dependency to the service Layer.

type Service struct {
   store BookingStore
   logger Logger
}

type ConsoleLogger struct{}

func (c *ConsoleLogger) Log (msg string) {
    fmt.Printf("[LOG]: %S\n", msg)
}
*/
1. We create a type for service. Service also implements the store, but the function returns only calls the store methods
func (s *Service)Book (b Booking) error{
    return s.store.Book(b)
} 
func (s *Service)ListBookings(movieID string)[]Booking{
    return s.store.ListBookings(movieID)
}
NB: The interface is later expanded to accomodate other functionalities ReleaseSeat() and ConfirmSeat() method, we has to be included in the BookStore interface and must be implemented by the store to satisfy the BookStore interface
==>The handler also implements these methods, by calling the respective methods, but it returns the JSON equivalent to the FrontEnd
func(h *handler)HoldSeat(w http.ResponseWriter, r *http.Request){
    //get data like movieID and seatID from FE
    //convert the JSON to Golang struct
    //use the data to call Book method on the store
    session, err:= h.svc.Book(data)
    if err!= nil {}

    utils.WriteJSON()

}
2. But we access the store through service. So the field of service struct is store. For the test, we only define the struct and create its constructor.


### FLOW WITH TEST
1. create a store that implements the store Interface
2. Inject the store in the service Layer
3. call the methods on the service and pass in the booking details
_, err:= svc.Book(Booking{
    MovieID: "screen-1",
    SeatID: "A1",
    UserID: uuid.New().String(),
})

### service.method.model/data

##TO DISPLAY INFO/ DATA TO THE FRONT-END
##GET REQUEST FROM THE FE
==> FE access the path /movies, and the Handler function is called. The Handler function also calls the Data storage layer to get the data. The handler function then retruns/sends the JSON data to the FE
1. The storage has functions/methods on the store.
2. The service Layer Accepts the storage
3. The handler Accepts the service Layer
4. The Handler is the function that will be hit when user access the endpoint. 
5. The Handler function calls the store function. That is a function inside a function. The Handler function calls the store function through the service layer
##DISPLAY DATA TO THE FE WITH AN IN-MEMORY STORE STRUCT(WITHOUT CALLS TO BACKEND DATA STORE)
#USING HARDCODED DATA
==> To list Movies: at /movies, listMovies, we created a struct with JSON tags (which serves as our data store). We created a variable of type of the struct we just created and populate it with data. We then created the listMovies function/Handler function, which accepts the variable data we just created and populated by hardcoding along with Writer and Reader, and returns JSON data to the Front-End. An helper/utility function WriteJSON is good for this purpose, because you can use it across Golang Projects. We need to send the struct to the FE, so we convert it to JSON by using the utility function. The struct has JSON tags. This is automatic Marhsalling in Golang. (localhost:8080/movies)
We are serving the static file in the homepage ("GET /", http.FileServer(http.Dir(static)))
#USING A DB DATA
==> To list Bookings at /seats: we have a Redis store for this that implements the Bookings struct. The service Layer also implments the BookingStore interface and accepts any storage that implements the store. Remember, the Redis store has a listBooking function. We then have an Handler function, which is the function that gets called when we access the URL endpoint. We call this the listSeats function. The listSeats handler function calls the listBooking storage function to get its data. In order to decouple the data from storage side from what we display to frontEnd (we want to hide some fields from the frontEnd), so we create a different struct SeatInfo for this purpose. The struct has JSON tags. Inside the listSeats handler function, we call the listBooking(database method/ domain method) and populate the Seats/SeatInfo data type and then display it as JSON. Remember the listBookings returns a slice of Booking. We populate this data on the Seats slice that we created in the listSeats handler function

main.go :
store:= booking.NewRedisStore(redis.NewClient("localhost:6379"))
svc:= booking.NewService(store)
bookingHandler := booking.NewHandler(svc)

mux.HandleFunc("GET /movies/{movieID}/seats", bookingHandler.ListSeats)
mux.HandleFunc("POST /movies/{movieID}/seats/{seatID}/hold", bookingHandler.HoldSeat)
mux.HandleFunc("PUT /sessions/{sessionID}/confirm", bookingHandler.ConfirmSession)
mux.HandleFunc("DELETE /session/{sessionID}", bookingHandler.Release)
UI: clicking/selecting on the seat eg 4, calls HoldSeat func from the UI and creates a hold on the particular seat. So we Rinse and repeat the process of creating a method on data store. Then creating an Handler that calls the store function. So that when the FE hit the path in Handler, the Handler func is called, which in turns call the data store method, then it retruns JSON info to the FE.

##FLOW FROM FRONT-END TO BACKEND WITH (POST/PUT) HANDLER FUNCTIONS
1. the user sends requests with some data eg seatID, UserID, etc.
2. We extract that information from the payLoad. We need to convert the JSON date from FE to a Go struct, so we create a variable to store it. 
3. We then use the Go struct data to call the store method eg in the HoldSeat Handler, we called the Book method:
session, err:= h.svc.Book(data). We use the result from store to Respond to the FE by converting it to JSON through our WriteJSON util func .
5. We can then use the information as a variable to access the storage layer method, eg to book a seat by calling the Book method on the store.
6. check the HoldSeat() handler function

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

MARSHAL / UNMARSHAL
-Used when Go data structure needs to exchange data with External Systems like
FRONT-END and DATA-BASE SYSTEMS
/*
json.Marshal(b) in hold func (in redis_store.go) performs serialization. It converts a high-level Go data structure (the Booking struct) into a format that can be stored in an external database- in this case, Redis.
Here is a breakdown of why it is used and what it specifically does:
1. The transformation: Redis is primary a key-value store. While it 
can store strings, it doesnt know what a Go Booking struct is.
-Input: A Go struct (eg., Booking{ID: "123", movieID: "A1"})
-Output: A byte slice([]byte) containing the JSON representation (eg.,
{"id":"123", "movie_id":"A1"}).
2. Storage Compatibility: The line res:= s.rdb.SetArgs(ctx, key, val, ...)
uses val as the value for the Redis key. By marshaling the struct into
JSON, you are turning a complex object into a "blob" of text that Redis
can easily save under a key like seat:movie123:A1
3. Step-by-step Logic in the Code
-Preparation: You generate a new id and assign it to b.ID
-Marshaling: json.Marshal(b) takes the updated Booking struct and convert
it into a JSON byte array
-Persistence: That byte array is sent to Redis. Because you used the "NX"
(Not Exists) mode, Redis will only save this JSON if that specific 
seat isnt already "held" by someone else.
WHY JSON: Simplicity: It is an easy way to store multiple fields (UserID,
Status, ExpiresAt) inside a single Redis string value

In the ListBookings func(in redis_store.go), we are getting some data from the DB, which is in JSON and we need to convert it to Go structure (Booking struct).
session, err := parseSession(val)
This is the inverse of the json.Marshal above. While json.Marshal turns
a Go struct into a JSON string to save it in redis, parseSession
takes that JSON string retrieved from Redis and turns it back into a
Go Booking struct, so your program can use it.
WHAT IT DOES(step-by-step)
1. Input: It receives a string (or byte slice) named val, which is the
raw JSON data fetched from Redis(eg {"id":"...", "movie_id":"...","seat_id":"..."})
2. Unmarshaling: Inside the function, it calls json.Unmarshal([]byte(val), &booking)
. This maps the JSON keys to the corresponding fields in your Booking
struct
3. It returns a populated Booking object and an error (which the ListBookings
func checks to decide whether to skip that specific entry)

The FULL CIRCLE LOGIC: A look into the data flow
1. step 1(The hold func): Go struct -> json.Marshal -> Redis(JSON string)
2. step 2(The ListBookings func): Redis (JSON string) -> s.rdb.Get -> parseSession -> Go struct

WHy is it a separate function? You will notice your code doesnt just call json.Unmarshal
directly. It uses a wrapper called parseSession. This is a common pattern
in Go for a few reasons: Error handling, Data Transformation, Consistency?

*/