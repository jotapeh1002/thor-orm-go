package db

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

/* -------------------------------------------------------------------------- */
/*                           conection to database                            */
/* -------------------------------------------------------------------------- */

type ThorConn struct {
	DB *sql.DB
}

func NewThorConn(dataSourceName string, driverName string) (*ThorConn, error) {
/**
     *  Postgres = pgx / postgres
     *  SQLite = sqlite / sqlite3
     *  MySQL = mysql
     */

/** a default value if driverName is null */
	if driverName == "" {
		driverName = "pgx"
	}

/** conection to database */
	conn, err := sql.Open(driverName, dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("db: error connecting to database: %w", err)
	}

/** Ping the database to see if it's working. */
	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("db: error connecting to database: %w", err)
	}

	return &ThorConn{
		DB: conn,
	}, nil
}