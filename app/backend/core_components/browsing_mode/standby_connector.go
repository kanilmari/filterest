// standby_connector.go
// Makes ordinary request transactions compatible with a PostgreSQL standby.
// Keeps the existing role-specific connectors and delegates SQL unchanged.
// PostgreSQL recovery is the write boundary; no SQL inspection is performed.
package browsing_mode

import (
	"context"
	"database/sql/driver"
	"fmt"
)

type standbyConnector struct{ driver.Connector }
type standbyConnection struct{ driver.Conn }

// Connector verifies every new connection and sets transaction options to read-only.
func Connector(base driver.Connector) driver.Connector { return &standbyConnector{base} }
func (c *standbyConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	q, ok := conn.(driver.QueryerContext)
	if !ok {
		conn.Close()
		return nil, fmt.Errorf("standby connector requires contextual queries")
	}
	rows, err := q.QueryContext(ctx, "SELECT pg_is_in_recovery() AND NOT (SELECT rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls FROM pg_roles WHERE rolname=current_user)", nil)
	if err != nil {
		conn.Close()
		return nil, err
	}
	values := make([]driver.Value, 1)
	err = rows.Next(values)
	closeErr := rows.Close()
	if err != nil || closeErr != nil || values[0] != true {
		conn.Close()
		return nil, fmt.Errorf("browsing requires a nonprivileged PostgreSQL standby connection")
	}
	return &standbyConnection{conn}, nil
}
func (c *standbyConnection) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}
func (c *standbyConnection) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	opts.ReadOnly = true
	if tx, ok := c.Conn.(driver.ConnBeginTx); ok {
		return tx.BeginTx(ctx, opts)
	}
	return nil, fmt.Errorf("standby connector requires contextual transactions")
}
func (c *standbyConnection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if q, ok := c.Conn.(driver.QueryerContext); ok {
		return q.QueryContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}
func (c *standbyConnection) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if q, ok := c.Conn.(driver.ExecerContext); ok {
		return q.ExecContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}
func (c *standbyConnection) Ping(ctx context.Context) error {
	if p, ok := c.Conn.(driver.Pinger); ok {
		return p.Ping(ctx)
	}
	return nil
}
func (c *standbyConnection) ResetSession(ctx context.Context) error {
	if p, ok := c.Conn.(driver.SessionResetter); ok {
		return p.ResetSession(ctx)
	}
	return nil
}
func (c *standbyConnection) IsValid() bool {
	if p, ok := c.Conn.(driver.Validator); ok {
		return p.IsValid()
	}
	return true
}
