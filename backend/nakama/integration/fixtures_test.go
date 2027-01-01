package integration

import (
	"encoding/json"
	"fmt"
	"legenz/internal/games"
	"legenz/internal/room"
	"math/rand"
	"os"
	"testing"
)

func TestClientFixtures(t *testing.T) {
	path := os.Getenv("LEGENZ_FIXTURES")
	if path == "" {
		t.Skip("provide LEGENZ_FIXTURES output path")
	}
	r := room.New(room.Config{Owner: "a", Mode: "Private", Code: "JADE842K", Seed: 1}, 0)
	r.Join("a", "Karim", 2)
	r.Join("b", "Mira", 7)
	snapshots := map[string]any{"Catalog": room.Catalog()}
	capture := func(key string, p *room.Player) {
		data, err := json.Marshal(r.View(p))
		if err != nil {
			t.Fatal(key, err)
		}
		snapshots[key] = json.RawMessage(data)
	}
	p := r.P[2]
	capture("Lobby", p)
	r.Apply("a", room.Command{Action: "start", ID: "1"})
	for _, now := range []int64{0, 15000, 45000, 70000, 120000, 175000, 180000} {
		r.Advance(now)
		capture(r.Phase, p)
	}
	for id := 1; id <= 52; id++ {
		role := games.Role(id)
		if role == 5 {
			continue
		}
		me := r.P[role]
		me.Bot = false
		me.Connected = true
		me.Name = "Karim"
		me.ID = "human"
		r.Next[role] = id
		tasks := games.Set(rand.New(rand.NewSource(37)), id)
		for i := range r.Pair {
			if r.Pair[i].Seats[0] == role {
				r.Pair[i].Game = id
				r.Pair[i].Holder = 0
				r.Pair[i].Bidder = 0
			}
		}
		for step, task := range tasks {
			if step > 2 {
				break
			}
			me.Turns = room.Run{Game: id, Step: step, Tasks: tasks, Since: r.Now, Deadline: r.Now + int64(task.Seconds)*1000, Limit: r.End, ID: fmt.Sprintf("%d-%d", id, step)}
			if task.Study != "" {
				me.Turns.StudyUntil = r.Now + int64(task.StudyMS)
				capture(fmt.Sprintf("study-%d-%d", id, step), me)
				me.Turns.StudyUntil = 0
			}
			capture(fmt.Sprintf("game-%02d-%d", id, step), me)
		}
	}
	for _, id := range []int{46, 49, 50, 52} {
		test := room.New(room.Config{Mode: "Private", Owner: "h", Seed: int64(id)}, 0)
		test.Join("h", "Karim", 0)
		test.Apply("h", room.Command{Action: "start", ID: "hi"})
		for _, v := range []int{46, 49, 50, 52} {
			if v != id {
				test.Banned[v] = true
			}
		}
		test.Advance(120000 + 11*60000)
		if test.EventData.Game != id {
			t.Fatal(id)
		}
		for step := 0; step < 5; step++ {
			seat := 0
			if id == 49 {
				seat = step
			}
			board := test.View(test.P[seat])
			if board.Card == nil {
				break
			}
			snapshots[fmt.Sprintf("team-%d-%d", id, step)] = board
			if id == 49 {
				snapshots[fmt.Sprintf("team-wait-%d", step)] = test.View(test.P[(seat+1)%5])
			}
			test.Advance(test.LastWall + board.Time)
			if test.Phase != "Event" {
				break
			}
		}
	}
	for _, minute := range []int64{4, 8, 15} {
		test := room.New(room.Config{Mode: "Practice", Owner: "p", Seed: minute}, 0)
		test.Join("p", "Karim", 0)
		test.Apply("p", room.Command{Action: "start", ID: "go"})
		test.Advance(120000 + minute*60000)
		for step := 0; step < 5 && test.Phase == "Event"; step++ {
			board := test.View(test.P[0])
			if board.Card == nil {
				break
			}
			if board.StudyLeft > 0 {
				snapshots[fmt.Sprintf("study-%s-%d", test.Event, step)] = board
				test.Advance(test.LastWall + board.StudyLeft)
				board = test.View(test.P[0])
			}
			snapshots[fmt.Sprintf("team-%s-%d", test.Event, step)] = board
			test.Advance(test.LastWall + board.Time)
		}
	}
	draw := room.New(room.Config{Mode: "Private", Seed: 888, Owner: "a", Code: "INK12345"}, 0)
	for i, id := range map[int]string{1: "a", 4: "b", 6: "c", 9: "d"} {
		draw.Join(id, "Teammate", i)
	}
	draw.Apply("a", room.Command{Action: "start", ID: "start"})
	draw.Advance(175000)
	draw.Next[4] = 43
	for _, id := range []string{"a", "c"} {
		draw.Apply(id, room.Command{Action: "volunteer", ID: "yes"})
	}
	draw.Advance(180000)
	// Fix the drawing target to match the strokes below.
	draw.P[4].Current().Answer = "Sailboat"
	snapshots["game-sketch"] = draw.View(draw.P[4])
	ink := []int{128<<8 | 30, 92<<8 | 155, 128<<8 | 155, 128<<8 | 30, -1, 130<<8 | 60, 153<<8 | 155, 130<<8 | 155, 130<<8 | 60, -1, 79<<8 | 168, 178<<8 | 168, 160<<8 | 222, 100<<8 | 222, 79<<8 | 168}
	if !draw.Apply("b", room.Command{Action: "sketch", ID: "ink", Picks: ink, Question: draw.P[4].Turns.ID}) {
		t.Fatal("drawing fixture")
	}
	snapshots["game-guess"] = draw.View(draw.P[1])
	r.Done = true
	r.Winner = 0
	r.Phase = "Results"
	r.Notice = "Blue wins"
	capture("Results", p)
	data, err := json.Marshal(snapshots)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
