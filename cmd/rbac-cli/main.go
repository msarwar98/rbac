package main

import (
	"RBAC/rbac"
	"fmt"
	"log"
)

func main() {
	store, err := rbac.New("sqlite3", "rbac.sqlite3")
	if err != nil {
		log.Fatal(err)
	}

	store.AddUser("bob")
	store.AddRole("user")
	store.AssignRole("bob", "user")

	ok, _ := store.HasRole("bob", "user")
	fmt.Println("bob has user role:", ok)
}
