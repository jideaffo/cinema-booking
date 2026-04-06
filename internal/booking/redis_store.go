package booking

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

    "github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = 2 * time.Minute

//RedisStore implements session-based seat booking backed by Redis
//key design:
//seat:{movieID}:{seatID} -> session JSON (TTL =held, no TTL = confirmed)
//session:{sessionID}.    -> seat key (reverse lookup)

//Book, ListBookings, Confirm, hold and Release Methods on the Redis store
//The BookStore Interface had to be adjusted to accomodate this new features(Confirm, hold, Release)

type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client)*RedisStore{
	return &RedisStore{rdb: rdb}
}

// sessionKey builds the reverse-lookup key for a session
func sessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (s *RedisStore) Book(b Booking)(Booking, error) {
	session, err := s.hold(b)
	if err != nil {
		return Booking{}, err
	}

	log.Printf("Session booked %v", session)
	return session, nil
}

func (s *RedisStore)hold(b Booking)(Booking, error){
	id := uuid.New().String()
	now:= time.Now()
	ctx := context.Background()
	key := fmt.Sprintf("seat:%s:%s", b.MovieID, b.SeatID)

	b.ID = id
	val, _ := json.Marshal(b)

	res:= s.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX", // set if not exists
		TTL: defaultHoldTTL,
	})
	ok:= res.Val() == "OK"
	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	s.rdb.Set(ctx, sessionKey(id), key, defaultHoldTTL)

	return Booking{
		ID: id,
		MovieID: b.MovieID,
		SeatID: b.SeatID,
		UserID: b.UserID,
		Status: "held",
		ExpiresAt: now.Add(defaultHoldTTL),
	}, nil
}
/*
json.Marshal(b) in hold func performs serialization. It converts a high-level Go data
structure (the Booking struct) into a format that can be stored in an 
external database- in this case, Redis.
Here is a breakdown of why it is used and what it specifically does:
1. The transformation: Redis is primary a key-value store. While it 
can store strings, it doesnt know what s Go Booking struct is.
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

In the ListBookings func, we are getting some data from the DB, which
is in JSON and we need to convert it to Go structure (Booking struct).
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

func (s *RedisStore) ListBookings(movieID string)[]Booking{
	pattern := fmt.Sprintf("seat:%s:*", movieID)
	var sessions []Booking

	ctx := context.Background()

	iter := s.rdb.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx){
		val, err:= s.rdb.Get(ctx, iter.Val()).Result()
		if err != nil{
			continue
		}
		session, err := parseSession(val)
		if err != nil{
			continue
		}
		sessions = append(sessions, session)
	}
	return sessions
}

func parseSession(val string)(Booking, error){
	var data Booking
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return Booking{}, nil
	}
	return Booking{
		ID: data.ID,
		MovieID: data.MovieID,
		UserID: data.UserID,
		Status: data.Status,
	}, nil
}

//Confirm converts a held session into a permanent booking
//Remove the TTL (PERSIST) so they never expires
func (s *RedisStore)Confirm (ctx context.Context, sessionID string, userID string)(Booking, error){
	session, sk, err := s.getSession(ctx, sessionID, userID)
	if err != nil {
		return Booking{}, err
	}

	s.rdb.Persist(ctx, sk)
	s.rdb.Persist(ctx, sessionKey(sessionID))

	session.Status = "confirmed"
	data := Booking{
		ID: session.ID,
		MovieID: string(session.MovieID),
		SeatID: session.SeatID,
		UserID: session.UserID, 
		Status: "confirmed",
	}
	val, _:= json.Marshal(data)
	s.rdb.Set(ctx, sk, val, 0)

	return session, nil
}

func (s *RedisStore) getSession(ctx context.Context, sessionID string, userID string)(Booking, string, error){
	sk, err:= s.rdb.Get(ctx, sessionKey(sessionID)).Result()
    if err != nil {
		return Booking{}, "", err
	}

	val, err := s.rdb.Get(ctx, sk).Result()
	if err != nil {
		return Booking{}, "", err
	}

	session, err := parseSession(val)
	if err != nil {
		return Booking{}, "", err
	}

	return session, sk, nil
}

func (s *RedisStore) Release(ctx context.Context, sessionID string, userID string) error {
	_, sk, err := s.getSession(ctx, sessionID, userID)
	if err != nil {
		return  err
	}

	s.rdb.Del(ctx, sk, sessionKey(sessionID))
	return  nil
}