package integration

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"legenz/internal/records"
	"legenz/internal/room"
	"os"
	"testing"
	"time"
)

func TestAtomicReceipt(t *testing.T) {
	url := os.Getenv("LEGENZ_TEST_DATABASE")
	if url == "" {
		t.Skip("Set LEGENZ_TEST_DATABASE to an isolated disposable PostgreSQL database")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = records.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	r := room.New(room.Config{Mode: "Ranked", Owner: "10000000-0000-0000-0000-000000000000"}, 0)
	for i := range 10 {
		id := fmt.Sprintf("%d0000000-0000-0000-0000-000000000000", i)
		if err = records.Save(ctx, db, id, "A", map[string]any{"motion": false}); err != nil {
			t.Fatal(err)
		}
		if !r.Join(id, "A", i) {
			t.Fatal(i)
		}
	}
	if err = records.SendNote(ctx, db, r.P[0].ID, r.P[1].ID, "Hello"); err != nil {
		t.Fatal(err)
	}
	r.Done = true
	r.Winner = 0
	id := fmt.Sprintf("test-%d", time.Now().UnixNano())
	for range 2 {
		if err := records.Settle(ctx, db, id, r); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err = db.QueryRow("SELECT count(*) FROM legenz.history WHERE match_id=$1", id).Scan(&n); err != nil || n != 10 {
		t.Fatal(n, err)
	}
	p, err := records.Load(ctx, db, r.P[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Notes) == 0 || p.Notes[0].Text != "Hello" {
		t.Fatal("message not received")
	}
	if len(p.History) == 0 || p.Ranks[1].Games != len(p.History) || p.Mastery["Cipher"] != 60*len(p.History) {
		t.Fatal(p)
	}
	r.P[9].ID = r.P[1].ID
	if err = records.Settle(ctx, db, id+"-broken", r); err == nil {
		t.Fatal("expected unique constraint failure")
	}
	if err = db.QueryRow("SELECT count(*) FROM legenz.receipts WHERE match_id=$1", id+"-broken").Scan(&n); err != nil || n != 0 {
		t.Fatal("rollback", n, err)
	}
}
