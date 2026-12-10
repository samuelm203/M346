package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func fib(n int) int {
	if n <= 2 {
		return 1
	}
	return fib(n-1) + fib(n-2)
}

func fibonacciHandler(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 0 {
		http.Error(w, "n muss eine ganze Zahl", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	for i := 1; i <= n; i++ {
		fmt.Fprintln(w, fib(i))
	}
}

func main() {
	http.HandleFunc("GET /fibonacci/{n}", fibonacciHandler)

	log.Fatal(http.ListenAndServe("localhost:2000", nil))
}
