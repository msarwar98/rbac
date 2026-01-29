package rbac

import "database/sql"

func (s *Store) AddUser(username string) error {
	q := `INSERT INTO rbac_users (username) VALUES (?)`
	_, err := s.db.Exec(s.rewritePlaceholders(q), username)
	return err
}

func (s *Store) AddRole(role string) error {
	q := `INSERT INTO rbac_roles (name) VALUES (?)`
	_, err := s.db.Exec(s.rewritePlaceholders(q), role)
	return err
}

func (s *Store) AssignRole(username, role string) error {
	q := `
		INSERT INTO rbac_user_roles (user_id, role_id)
		SELECT u.id, r.id
		FROM rbac_users u
		JOIN rbac_roles r ON r.name = ?
		WHERE u.username = ?
		`
	_, err := s.db.Exec(
		s.rewritePlaceholders(q),
		role,
		username,
	)
	return err
}

func (s *Store) HasRole(username, role string) (bool, error) {
	q := `
		SELECT 1
		FROM rbac_user_roles ur
		JOIN rbac_users u ON u.id = ur.user_id
		JOIN rbac_roles r ON r.id = ur.role_id
		WHERE u.username = ? AND r.name = ?
		LIMIT 1
		`
	row := s.db.QueryRow(
		s.rewritePlaceholders(q),
		username,
		role,
	)

	var x int
	if err := row.Scan(&x); err == sql.ErrNoRows {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, nil
}
