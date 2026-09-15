package main

// TestPartiality — B3's terminal-level partiality declaration (refused-claim COUNT, never text) plus the
// deliberate refusal notice (allRefused, the "every claim/line refused" flag that closes the
// andrew-bolton silence — see partiality()'s own doc comment for the full reasoning). Pure unit coverage
// of the new helper: no fixture, no HTTP, no build tag — partiality() reads only the Class field it is
// handed.
import "testing"

func TestPartiality(t *testing.T) {
	cases := []struct {
		name        string
		claims      []wireClaim
		wantRefused int
		wantAll     bool
	}{
		{name: "empty", claims: nil, wantRefused: 0, wantAll: false},
		{
			name: "all measured",
			claims: []wireClaim{
				{Class: "measured"}, {Class: "measured"},
			},
			wantRefused: 0, wantAll: false,
		},
		{
			name: "mixed — the ordinary partial case",
			claims: []wireClaim{
				{Class: "measured"}, {Class: "ungrounded"}, {Class: "ungrounded"},
			},
			wantRefused: 2, wantAll: false,
		},
		{
			name: "every claim ungrounded — the deliberate refusal notice fires",
			claims: []wireClaim{
				{Class: "ungrounded"},
			},
			wantRefused: 1, wantAll: true,
		},
		{
			name: "inferred/computed claims do not count as refused",
			claims: []wireClaim{
				{Class: "inferred"}, {Class: "computed"}, {Class: "ungrounded"},
			},
			wantRefused: 1, wantAll: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			refused, all := partiality(c.claims)
			if refused != c.wantRefused || all != c.wantAll {
				t.Fatalf("partiality(%+v) = (%d, %v), want (%d, %v)",
					c.claims, refused, all, c.wantRefused, c.wantAll)
			}
		})
	}
}
