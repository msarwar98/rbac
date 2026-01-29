package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"RBAC/rbac"
	"sync"
)

var (
	store *rbac.Store
	lock  sync.Mutex
)

//export Init
func Init(driver *C.char, dsn *C.char) C.int {
	lock.Lock()
	defer lock.Unlock()

	s, err := rbac.New(
		C.GoString(driver),
		C.GoString(dsn),
	)
	if err != nil {
		return 0
	}
	store = s
	return 1
}

//export AddUser
func AddUser(u *C.char) {
	store.AddUser(C.GoString(u))
}

//export AddRole
func AddRole(r *C.char) {
	store.AddRole(C.GoString(r))
}

//export AssignRole
func AssignRole(u, r *C.char) {
	store.AssignRole(C.GoString(u), C.GoString(r))
}

//export HasRole
func HasRole(u, r *C.char) C.int {
	ok, _ := store.HasRole(
		C.GoString(u),
		C.GoString(r),
	)
	if ok {
		return 1
	}
	return 0
}

func main() {}
