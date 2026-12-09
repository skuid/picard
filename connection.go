package picard

import (
	"database/sql"
	"slices"
	"time"

	"github.com/lib/pq"
)

var conn *sql.DB

type ConnectionProps struct {
	ConnString string
	Driver     string
	// Deprecated: ServiceName no longer enables tracing, because Datadog tracing has been removed from picard.
	// It only keeps a custom Driver name working: when set, an unregistered Driver name is registered as a plain Postgres driver.
	ServiceName  *string
	MaxIdleConns *int
	MaxOpenConns *int
	MaxLifeTime  *int
}

func testConnection(db *sql.DB) error {
	var err error
	if err = db.Ping(); err != nil {
		return err
	}

	if conn != nil {
		conn.Close()
	}
	conn = db
	return nil
}

// CreateConnection creates a database connection using the provided arguments.
//
// Deprecated: use NewConnection.
func CreateConnection(connstr string) error {
	db, err := sql.Open("postgres", connstr)
	if err != nil {
		return err
	}
	return testConnection(db)
}

// CreateTracedConnection creates a database connection using the provided arguments.
// Datadog tracing has been removed from picard, so serviceName is ignored and this behaves like CreateConnection.
//
// Deprecated: use NewConnection.
func CreateTracedConnection(connstr, serviceName string) error {
	return CreateConnection(connstr)
}

// NewConnection creates a database connection using the provided arguments
func NewConnection(props ConnectionProps) error {
	if props.Driver == "" {
		props.Driver = "postgres"
	}

	// Callers that set ServiceName used to get props.Driver registered by picard (as a traced wrapper).
	// Keep that name valid so they don't hit "unknown driver".
	if props.ServiceName != nil && !slices.Contains(sql.Drivers(), props.Driver) {
		sql.Register(props.Driver, &pq.Driver{})
	}

	db, err := sql.Open(props.Driver, props.ConnString)
	if err != nil {
		return err
	}

	if props.MaxIdleConns != nil {
		db.SetMaxIdleConns(*props.MaxIdleConns)
	}

	if props.MaxLifeTime != nil {
		db.SetConnMaxLifetime(time.Duration(*props.MaxLifeTime * int(time.Second)))
	}

	if props.MaxOpenConns != nil {
		db.SetMaxOpenConns(*props.MaxOpenConns)
	}

	return testConnection(db)
}

// GetConnection gets a connection if it has already been initialized
func GetConnection() *sql.DB {
	return conn
}

// SetConnection allows clients to place an external database connection into picard
func SetConnection(db *sql.DB) {
	conn = db
}

// CloseConnection closes the database connection
func CloseConnection() {
	if conn != nil {
		conn.Close()
	}
}
