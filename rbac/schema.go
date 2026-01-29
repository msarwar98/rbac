package rbac

func schemaFor(driver string) string {
	switch driver {

	case "sqlite3":
		return `
CREATE TABLE IF NOT EXISTS rbac_users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS rbac_roles (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS rbac_user_roles (
	user_id INTEGER,
	role_id INTEGER,
	UNIQUE(user_id, role_id)
);
`

	case "postgres":
		return `
CREATE TABLE IF NOT EXISTS rbac_users (
	id BIGSERIAL PRIMARY KEY,
	username TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS rbac_roles (
	id BIGSERIAL PRIMARY KEY,
	name TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS rbac_user_roles (
	user_id BIGINT REFERENCES rbac_users(id),
	role_id BIGINT REFERENCES rbac_roles(id),
	UNIQUE(user_id, role_id)
);
`

	case "mysql":
		return `
CREATE TABLE IF NOT EXISTS rbac_users (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	username VARCHAR(255) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS rbac_roles (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	name VARCHAR(255) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS rbac_user_roles (
	user_id BIGINT,
	role_id BIGINT,
	UNIQUE(user_id, role_id)
);
`
	default:
		panic("unsupported db driver: " + driver)
	}
}
