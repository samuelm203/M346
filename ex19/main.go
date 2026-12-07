package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /fizzbuzz/{n}", func(w http.ResponseWriter, r *http.Request) {
		number, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || number <= 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		for i := 1; i <= number; i++ {
			if i%3 == 0 {
				if i%5 == 0 {
					fmt.Fprintln(w, "FizzBuzz")
				} else {
					fmt.Fprintln(w, "Fizz")
				}
			} else if i%5 == 0 {
				fmt.Fprintln(w, "Buzz")
			} else {
				fmt.Fprintln(w, i)
			}
		}
	})

	log.Fatal(http.ListenAndServe("localhost:1900", mux))
}
