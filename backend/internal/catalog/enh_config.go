package catalog

import (
	"context"
	"fmt"
	"time"
)

// EnhConfigAll returns every stored enhancement setting as key/value pairs.
func (c *Catalog) EnhConfigAll(ctx context.Context) (map[string]string, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	rows, err := c.db.QueryContext(ctx, `SELECT config_key, config_value FROM enh_config`)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh config: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("catalog: scan enh config: %w", err)
		}
		out[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("catalog: iterate enh config: %w", err)
	}
	return out, nil
}

// EnhConfigSetMany upserts enhancement settings in one short transaction.
func (c *Catalog) EnhConfigSetMany(ctx context.Context, values map[string]string) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if len(values) == 0 {
		return nil
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("catalog: begin enh config update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UnixMilli()
	for key, value := range values {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO enh_config (config_key, config_value, updated_at)
			VALUES (?, ?, ?)
			ON CONFLICT(config_key) DO UPDATE SET
				config_value = excluded.config_value,
				updated_at = excluded.updated_at`, key, value, now); err != nil {
			return fmt.Errorf("catalog: upsert enh config %q: %w", key, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("catalog: commit enh config update: %w", err)
	}
	return nil
}
