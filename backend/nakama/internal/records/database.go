package records

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"legenz/internal/games"
)

//go:embed schema.sql
var schema string

func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	for _, q := range games.Bank {
		raw, _ := json.Marshal(q)
		if _, err = tx.ExecContext(ctx, "INSERT INTO legenz.questions VALUES ($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING", q.ID, q.Version, q.Language, q.Status, string(raw)); err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT DISTINCT ON(id) content FROM legenz.questions WHERE status='approved' AND language='en' ORDER BY id,version DESC")
	if err != nil {
		return err
	}
	defer rows.Close()
	var bank []games.Question
	var counts [9]int
	for rows.Next() {
		var raw []byte
		var q games.Question
		if err = rows.Scan(&raw); err != nil {
			return err
		}
		if err = json.Unmarshal(raw, &q); err != nil {
			return err
		}
		bank = append(bank, q)
		if q.Game >= 5 && q.Game <= 8 {
			counts[q.Game]++
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if err = games.Validate(bank); err != nil {
		return err
	}
	for i := 5; i <= 8; i++ {
		if counts[i] < 5 {
			return fmt.Errorf("insufficient approved questions in %d", i)
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	games.Bank = bank
	return nil
}
