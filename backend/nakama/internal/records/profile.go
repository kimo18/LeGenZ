package records

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

type Profile struct {
	Notes     []Note
	Tag, Name string
	Ranks     [5]Rank
	Mastery   map[string]int
	History   []History
	Invites   []Invite
	Friends   []Friend
	Leaders   []Leader
	Settings  map[string]any
}

type History struct {
	Match, Mode, Champion, When string
	Outcome, Role, Mastery      int
}

type Invite struct{ Name, Code string }
type Friend struct {
	Online    bool
	Tag, Name string
	State     int
}

type Leader struct {
	Name, Badge string
	Role        int
}

func Save(ctx context.Context, db *sql.DB, id, name string, settings map[string]any) error {
	raw, err := json.Marshal(settings)
	if err != nil || len(raw) > 1024 {
		return fmt.Errorf("invalid settings")
	}
	res, err := db.ExecContext(ctx, "UPDATE legenz.profiles SET name=$2,settings=$3,updated=now() WHERE id=$1", id, name, string(raw))
	if err != nil {
		return err
	}
	if count, err := res.RowsAffected(); err != nil || count != 0 {
		return err
	}
	_, err = db.ExecContext(ctx, "INSERT INTO legenz.profiles(id,name,settings) VALUES($1,$2,$3) ON CONFLICT(id) DO UPDATE SET name=excluded.name,settings=excluded.settings,updated=now()", id, name, string(raw))
	return err
}

func Lookup(ctx context.Context, db *sql.DB, tag string) (string, error) {
	var id string
	err := db.QueryRowContext(ctx, "SELECT id FROM legenz.profiles WHERE tag=$1", strings.ToUpper(tag)).Scan(&id)
	if err == sql.ErrNoRows {
		err = db.QueryRowContext(ctx, "SELECT min(id::text) FROM legenz.profiles WHERE lower(name)=lower($1) HAVING count(*)=1", tag).Scan(&id)
	}
	return id, err
}

func Load(ctx context.Context, db *sql.DB, id string) (Profile, error) {
	p := Profile{Notes: []Note{}, Mastery: map[string]int{}, History: []History{}, Invites: []Invite{}, Friends: []Friend{}, Leaders: []Leader{}}
	var settings []byte
	if err := db.QueryRowContext(ctx, "SELECT name,tag,settings FROM legenz.profiles WHERE id=$1", id).Scan(&p.Name, &p.Tag, &settings); err != nil {
		return p, err
	}
	if err := json.Unmarshal(settings, &p.Settings); err != nil {
		return p, err
	}
	for i := range p.Ranks {
		p.Ranks[i].Badge = p.Ranks[i].Label(0)
	}
	queries := []struct {
		sql  string
		scan func(*sql.Rows) error
	}{
		{"SELECT p.name,p.tag,n.body,n.sender=$1 FROM legenz.notes n JOIN legenz.profiles p ON p.id=CASE WHEN n.sender=$1 THEN n.recipient ELSE n.sender END WHERE (sender=$1 OR recipient=$1) AND n.sent>now()-interval '24 hours' ORDER BY n.sent DESC LIMIT 30", func(rows *sql.Rows) error {
			var n Note
			err := rows.Scan(&n.Name, &n.Tag, &n.Text, &n.Self)
			p.Notes = append(p.Notes, n)
			return err
		}},
		{"SELECT champion,points FROM legenz.mastery WHERE id=$1", func(rows *sql.Rows) error {
			var c string
			var n int
			err := rows.Scan(&c, &n)
			p.Mastery[c] = n
			return err
		}},
		{"SELECT h.match_id,r.result->>'Mode',h.champion,to_char(r.created,'YYYY-MM-DD HH24:MI'),h.outcome,h.role,h.mastery FROM legenz.history h JOIN legenz.receipts r USING(match_id) WHERE h.id=$1 ORDER BY r.created DESC LIMIT 20", func(rows *sql.Rows) error {
			var h History
			err := rows.Scan(&h.Match, &h.Mode, &h.Champion, &h.When, &h.Outcome, &h.Role, &h.Mastery)
			p.History = append(p.History, h)
			return err
		}},
		{"SELECT p.name,i.code FROM legenz.inbox i JOIN legenz.profiles p ON p.id=i.sender WHERE recipient=$1 AND sent>now()-interval '10 minutes' ORDER BY sent DESC", func(rows *sql.Rows) error {
			var i Invite
			err := rows.Scan(&i.Name, &i.Code)
			p.Invites = append(p.Invites, i)
			return err
		}},
		{"WITH list AS (SELECT r.*,p.name,row_number() OVER(PARTITION BY role ORDER BY (games>=20 AND stars>=90) DESC,stars DESC,wins DESC,reached,id) AS pos FROM legenz.ranks r JOIN legenz.profiles p USING(id) WHERE season=1) SELECT id=$1,name,role,games,wins,draws,stars,pos FROM list WHERE id=$1 OR pos<=10 ORDER BY role,pos", func(rows *sql.Rows) error {
			var self bool
			var name string
			var role, place int
			var rank Rank
			if err := rows.Scan(&self, &name, &role, &rank.Games, &rank.Wins, &rank.Draws, &rank.Stars, &place); err != nil {
				return err
			}
			rank.Badge = rank.Label(place)
			if self {
				p.Ranks[role] = rank
			}
			if place <= 10 && rank.Games >= 5 {
				p.Leaders = append(p.Leaders, Leader{name, rank.Badge, role})
			}
			return nil
		}},
	}
	for _, q := range queries {
		rows, err := db.QueryContext(ctx, q.sql, id)
		if err != nil {
			return p, err
		}
		for rows.Next() {
			if err = q.scan(rows); err != nil {
				rows.Close()
				return p, err
			}
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return p, err
		}
	}
	return p, nil
}
