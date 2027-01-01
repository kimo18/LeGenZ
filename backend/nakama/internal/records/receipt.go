package records

import (
	"context"
	"database/sql"
	"encoding/json"
	"legenz/internal/room"
	"sort"
)

type Receipt struct {
	Awards        []room.Award
	Version, Mode string
	Winner        int
	HP            [2][4]int
	Clock         int64
	Seats         [10]Result
}

type Result struct {
	Name, Champion                                                              string
	Role, Wins, Right, Attempts, Outcome, Mastery, Assists, Farm, Defense, Team int
	Bot                                                                         bool
}

func Summary(r *room.Room) Receipt {
	rec := Receipt{Awards: r.Awards(), Version: "1.0", Mode: r.Mode, Winner: r.Winner, Clock: r.Elapsed(), HP: [2][4]int{r.S[0].HP, r.S[1].HP}}
	for i, p := range r.P {
		outcome := 0
		if r.Winner >= 0 {
			outcome = -1
			if r.Winner == i/5 {
				outcome = 1
			}
		}
		if p.Expired && r.Mode == "Ranked" {
			outcome = -1
		}
		points := 40
		if outcome == 1 {
			points += 20
		}
		if p.Bot || r.Mode == "Practice" {
			points = 0
		}
		rec.Seats[i] = Result{p.Name, room.Champions[i%5][p.Hero], i % 5, p.Wins, p.Right, p.Attempts, outcome, points, p.Assists, p.FarmGold, p.Defense, p.TeamRight, p.Bot}
	}
	return rec
}

// A receipt is the idempotency key. All rows commit together, including ranks.
// An interrupted live game has no receipt and changes no permanent data.
func Settle(ctx context.Context, db *sql.DB, id string, r *room.Room) error {
	if !r.Done {
		return nil
	}
	value := Summary(r)
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "INSERT INTO legenz.receipts(match_id,result) VALUES($1,$2) ON CONFLICT DO NOTHING", id, string(raw))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	order := []int{}
	for i, p := range r.P {
		if !p.Bot {
			order = append(order, i)
		}
	}
	sort.Slice(order, func(i, j int) bool { return r.P[order[i]].ID < r.P[order[j]].ID })
	for _, slot := range order {
		uid := r.P[slot].ID
		s := value.Seats[slot]
		if _, err = tx.ExecContext(ctx, "INSERT INTO legenz.history VALUES($1,$2,$3,$4,$5,$6)", uid, id, s.Role, s.Champion, s.Outcome, s.Mastery); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO legenz.mastery VALUES($1,$2,$3) ON CONFLICT(id,champion) DO UPDATE SET points=legenz.mastery.points+excluded.points", uid, s.Champion, s.Mastery); err != nil {
			return err
		}
		if r.Mode != "Ranked" {
			continue
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO legenz.ranks(id,season,role,games,wins,draws,stars) VALUES($1,1,$2,0,0,0,0) ON CONFLICT DO NOTHING", uid, s.Role); err != nil {
			return err
		}
		var a Rank
		if err = tx.QueryRowContext(ctx, "SELECT games,wins,draws,stars FROM legenz.ranks WHERE id=$1 AND season=1 AND role=$2 FOR UPDATE", uid, s.Role).Scan(&a.Games, &a.Wins, &a.Draws, &a.Stars); err != nil {
			return err
		}
		a.Update(s.Outcome)
		if _, err = tx.ExecContext(ctx, "UPDATE legenz.ranks SET games=$3,wins=$4,draws=$5,reached=CASE WHEN stars=$6 THEN reached ELSE now() END,stars=$6 WHERE id=$1 AND season=1 AND role=$2", uid, s.Role, a.Games, a.Wins, a.Draws, a.Stars); err != nil {
			return err
		}
	}
	return tx.Commit()
}
