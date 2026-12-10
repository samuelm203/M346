package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"sync"
)

type Address struct {
	Street string `json:"street"`
	Number uint   `json:"number"`
	Zip    uint   `json:"zip"`
	City   string `json:"city"`
}

var (
	addresses = []Address{}
	mu        sync.Mutex
)

func readAddress(r *http.Request) (Address, error) {
	var address Address
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return address, err
	}
	err = json.Unmarshal(data, &address)
	return address, err
}

func parseIndex(r *http.Request) (int, error) {
	return strconv.Atoi(r.PathValue("index"))
}

func exists(index int) bool {
	return index >= 0 && index < len(addresses)
}

func writeJSON(w http.ResponseWriter, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /address", func(w http.ResponseWriter, r *http.Request) {
		address, err := readAddress(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		addresses = append(addresses, address)
		index := len(addresses) - 1
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w, index)
	})

	mux.HandleFunc("GET /address", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, addresses)
	})

	mux.HandleFunc("GET /address/{index}", func(w http.ResponseWriter, r *http.Request) {
		index, err := parseIndex(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !exists(index) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, addresses[index])
	})

	mux.HandleFunc("PUT /address/{index}", func(w http.ResponseWriter, r *http.Request) {
		index, err := parseIndex(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		address, err := readAddress(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !exists(index) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		addresses[index] = address
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("DELETE /address/{index}", func(w http.ResponseWriter, r *http.Request) {
		index, err := parseIndex(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !exists(index) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		addresses = slices.Delete(addresses, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	})

	log.Println("Server läuft auf http://localhost:2100")
	log.Fatal(http.ListenAndServe("localhost:2100", mux))
}
