package rbac

import "testing"

func TestRBAC(t *testing.T) {
	store, err := New("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	store.AddUser("alice")
	store.AddRole("admin")
	store.AssignRole("alice", "admin")

	ok, err := store.HasRole("alice", "admin")
	if err != nil || !ok {
		t.Fatal("alice should have admin role")
	}
}
