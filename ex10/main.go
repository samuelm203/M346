package main

import "fmt"

func main() {
	var users = []string{"alice", "bob", "charlene", "dan", "erica", "freddy"}
	var servers = []string{"web", "db", "proxy", "backup"}

	total := len(users) * len(servers)
	needed := make([]string, total)

	i := 0
	for _, u := range users {
		for _, s := range servers {
			hostname := fmt.Sprintf("%s_%s", u, s)
			needed[i] = hostname
			i++
			fmt.Printf("len=%d, cap=%d, hostname=%s\n", len(needed), cap(needed), hostname)
		}
	}
	fmt.Printf("needed %d servers: %v\n", len(needed), needed)
}
