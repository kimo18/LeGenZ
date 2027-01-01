package room

import (
	"fmt"
	"testing"
)

func TestReady(t *testing.T) {
	r := New(Config{Owner: "0", Mode: "Ranked"}, 0)
	for i := range 10 {
		r.Join(fmt.Sprint(i), "Guest", i)
	}
	r.start(r.P[0])
	for i := range 9 {
		r.ready(r.P[i])
	}
	r.Advance(15000)
	if r.Phase != "Lobby" || r.P[9] != nil || r.Host != "0" {
		t.Fatal(r.Phase)
	}
	r.Join("9", "Nine", 9)
	r.start(r.P[0])
	for _, p := range r.P {
		r.ready(p)
	}
	if r.Phase != "Seats" {
		t.Fatal(r.Phase)
	}
}
