package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/heroiclabs/nakama-common/runtime"
	"legenz/internal/records"
	"legenz/internal/room"
	"strings"
	"unicode"
)

type hallInput struct {
	Action, Name, Tag, Code, Match, Detail string
	Settings                               map[string]any
}

func hall(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, raw string) (string, error) {
	uid, _ := ctx.Value(runtime.RUNTIME_CTX_USER_ID).(string)
	var q hallInput
	if uid == "" || len(raw) > 4096 || json.Unmarshal([]byte(raw), &q) != nil {
		return "", fail("Invalid Hall request")
	}
	switch q.Action {
	case "save":
		vars, _ := ctx.Value(runtime.RUNTIME_CTX_VARS).(map[string]string)
		q.Name = strings.TrimSpace(vars["player"])
		if q.Name == "" || len([]rune(q.Name)) > 18 || strings.IndexFunc(q.Name, func(c rune) bool {
			return !unicode.IsLetter(c) && !unicode.IsDigit(c) && !strings.ContainsRune(" -_", c)
		}) >= 0 {
			return "", fail("Use 1–18 letters, spaces or numbers")
		}
		if err := records.Save(ctx, db, uid, q.Name, q.Settings); err != nil {
			return "", fail("Profile save failed")
		}
		if err := nk.AccountUpdateId(ctx, uid, "", nil, q.Name, "", "", "", ""); err != nil {
			return "", fail("Name update failed")
		}
	case "add", "remove", "invite", "block", "message":
		id, err := records.Lookup(ctx, db, q.Tag)
		if err != nil || id == uid {
			return "", fail("No unique friend found. Try their tag.")
		}
		user, _ := ctx.Value(runtime.RUNTIME_CTX_USERNAME).(string)
		switch q.Action {
		case "add":
			err = nk.FriendsAdd(ctx, uid, user, []string{id}, nil, nil)
		case "remove":
			err = nk.FriendsDelete(ctx, uid, user, []string{id}, nil)
		case "block":
			err = nk.FriendsBlock(ctx, uid, user, []string{id}, nil)
			if err == nil {
				_, err = db.ExecContext(ctx, "DELETE FROM legenz.inbox WHERE (sender=$1 AND recipient=$2) OR (sender=$2 AND recipient=$1)", uid, id)
			}
			if err == nil {
				_, err = db.ExecContext(ctx, "DELETE FROM legenz.notes WHERE (sender=$1 AND recipient=$2) OR (sender=$2 AND recipient=$1)", uid, id)
			}
		case "invite", "message":
			state := 0
			friends, _, e := nk.FriendsList(ctx, uid, 100, &state, "")
			ok := false
			if e == nil {
				for _, f := range friends {
					if f.User.Id == id {
						ok = true
					}
				}
			}
			if q.Action == "message" {
				if !ok {
					return "", fail("Messages are only for friends")
				}
				if err = records.SendNote(ctx, db, uid, id, q.Detail); err != nil {
					return "", fail("Keep messages to 180 characters. Wait two seconds between sends.")
				}
				break
			}
			matchID := findCode(q.Code).ID
			if !ok || matchID == "" {
				return "", fail("Invites need a friend and an open room")
			}
			allowed, e := nk.MatchSignal(ctx, matchID, encode(Admission{ID: uid, Action: "member"}))
			if e != nil || allowed != "yes" {
				return "", fail("Join a lobby to invite friends")
			}
			_, err = db.ExecContext(ctx, "INSERT INTO legenz.inbox(sender,recipient,code) VALUES($1,$2,$3) ON CONFLICT(sender,recipient) DO UPDATE SET code=excluded.code,sent=now()", uid, id, q.Code)
		}
		if err != nil {
			return "", fail("Friend request failed")
		}
	case "report":
		if len(q.Detail) < 2 || len(q.Detail) > 400 {
			return "", fail("Describe the problem in 2–400 characters")
		}
		_, err := db.ExecContext(ctx, "INSERT INTO legenz.reports(id,match_id,detail) SELECT id,match_id,$3 FROM legenz.history WHERE id=$1 AND match_id=$2 ON CONFLICT(id,match_id) DO UPDATE SET detail=excluded.detail", uid, q.Match, q.Detail)
		if err != nil {
			return "", fail("Could not save report")
		}
	case "refresh":
	default:
		return "", fail("Unknown Hall action")
	}
	p, err := records.Load(ctx, db, uid)
	if err != nil {
		logger.Error("profile: %v", err)
		return "", fail("Could not load profile")
	}
	p.Friends, _, err = friendRoster(ctx, db, nk, uid)
	if err != nil {
		return "", err
	}
	return encode(map[string]any{"Profile": p, "Catalog": room.Catalog()}), nil
}

func friendRoster(ctx context.Context, db *sql.DB, nk runtime.NakamaModule, uid string) ([]records.Friend, []string, error) {
	friends, _, err := nk.FriendsList(ctx, uid, 100, nil, "")
	if err != nil {
		return nil, nil, fail("Could not load friends")
	}
	ids := make([]string, len(friends))
	for i, f := range friends {
		ids[i] = f.User.Id
	}
	rows, err := db.QueryContext(ctx, "SELECT id,tag FROM legenz.profiles WHERE id IN (SELECT jsonb_array_elements_text($1::jsonb)::uuid)", encode(ids))
	if err != nil {
		return nil, nil, fail("Could not load friend tags")
	}
	defer rows.Close()
	tags := map[string]string{}
	for rows.Next() {
		var id, tag string
		if err := rows.Scan(&id, &tag); err != nil {
			return nil, nil, fail("Invalid friend tag")
		}
		tags[id] = tag
	}
	if rows.Err() != nil {
		return nil, nil, fail("Could not read friend tags")
	}
	roster := make([]records.Friend, 0, len(friends))
	social.Lock()
	defer social.Unlock()
	for _, f := range friends {
		roster = append(roster, records.Friend{Online: f.User.Online || social.groups[f.User.Id] != nil, Tag: tags[f.User.Id], Name: f.User.DisplayName, State: int(f.State.Value)})
	}
	return roster, ids, nil
}
