package records

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

type Note struct {
	Name, Tag, Text string
	Self            bool
}

func SendNote(ctx context.Context, db *sql.DB, from, to, body string) error {
	body = strings.Join(strings.Fields(body), " ")
	if body == "" || len([]rune(body)) > 180 {
		return errors.New("invalid note")
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM legenz.notes WHERE sent < now()-interval '24 hours'"); err != nil {
		return err
	}
	result, err := db.ExecContext(ctx, "INSERT INTO legenz.notes(sender,recipient,body) SELECT $1,$2,$3 WHERE NOT EXISTS (SELECT 1 FROM legenz.notes WHERE sender=$1 AND sent>now()-interval '2 seconds')", from, to, body)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if n == 0 {
		return errors.New("wait between messages")
	}
	return err
}
