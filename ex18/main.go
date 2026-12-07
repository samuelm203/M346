package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func toCelsius(temp float64, unit string) (float64, bool) {
	switch unit {
	case "c":
		return temp, true
	case "f":
		return (temp - 32) * 5 / 9, true
	case "k":
		return temp - 273.15, true
	}
	return 0, false
}

func fromCelsius(celsius float64, unit string) (float64, bool) {
	switch unit {
	case "c":
		return celsius, true
	case "f":
		return celsius*9/5 + 32, true
	case "k":
		return celsius + 273.15, true
	}
	return 0, false
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tempconv", func(w http.ResponseWriter, r *http.Request) {
		from := strings.ToLower(r.URL.Query().Get("from"))
		to := strings.ToLower(r.URL.Query().Get("to"))

		temp, err := strconv.ParseFloat(r.URL.Query().Get("temp"), 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		celsius, ok := toCelsius(temp, from)
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		result, ok := fromCelsius(celsius, to)
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, "%.2f\n", result)
	})

	log.Fatal(http.ListenAndServe("localhost:1800", mux))
}
