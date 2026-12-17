//go:build ignore

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json") // set the content type for web API response
	w.WriteHeader(status)                              // then write the header and status in the header

	// finally write the value into the json. If it doesnt work just log but no error
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode JSON response: %v", err)
	}
}

type Store struct {
	mu    sync.RWMutex // readers writer lock. Inf readers, 1 writer
	items map[string]Item
}

// ROUTER FUNCTIONS

func (s *Store) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // http path value domain.com/{id}

	s.mu.RLock() // prevent writers from writing, others can still read

	item, ok := s.items[id] // get the item at element id in the map, destructure it

	s.mu.RUnlock()

	if !ok {
		// 400, send it back
		http.Error(w, "Could not find id in items", http.StatusNotFound)
	} else {
		// found, write a JSON response and send it
		writeJSON(w, http.StatusOK, item)
	}
}

func (s *Store) create(w http.ResponseWriter, r *http.Request) {
	var item Item // declare uninitalized memory for item, around a C structure, can be on stack

	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	} else {
		// critical section
		s.mu.Lock()
		s.items[item.ID] = item // simple mutation, requires getting the mutable pointer and setting it
		s.mu.Unlock()

		// response, take the w as a handle, the http response writing
		writeJSON(w, http.StatusCreated, item)
	}
}

// log everything, take the next http req
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(
		// push a lambda funnction into the callback for the logging handler so it calls it when it logs
		func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()                                             // take current timestamp
			next.ServeHTTP(w, r)                                            // do the actual req
			log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start)) // then print that we did it
		})
}

func main() {
	s := &Store{items: map[string]Item{}}

	mux := http.NewServeMux() // create a multiplexer to decode the request

	mux.HandleFunc("GET /items/{id}", s.get)
	mux.HandleFunc("POST /items", s.create)

	// when something happens, we log a fatal message from the return result of listen and serve
	// in normal conditions it just runs listen and serve and doesnt return at all so it doesnt reach the log fatal
	// it passes logging mux to the runnning server
	log.Fatal(http.ListenAndServe(":8080", logging(mux)))
}
