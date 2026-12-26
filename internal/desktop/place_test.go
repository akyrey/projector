package desktop_test

import (
	"testing"

	"github.com/akyrey/projector/internal/desktop"
)

func TestPlaceWindow(t *testing.T) {
	laptop := desktop.Rect{X: 0, Y: 25, Width: 1512, Height: 920}         // primary, below the menu bar
	external := desktop.Rect{X: 1512, Y: -300, Width: 2560, Height: 1415} // to the right, taller
	screens := []desktop.Rect{laptop, external}
	minSize := desktop.Size{Width: 900, Height: 600}

	for _, tc := range []struct {
		name    string
		saved   desktop.Bounds
		screens []desktop.Rect
		want    desktop.Placement
		wantOK  bool
	}{
		{
			name:   "fits where it was",
			saved:  desktop.Bounds{X: 100, Y: 80, Width: 1200, Height: 800},
			want:   desktop.Placement{X: 100, Y: 80, Width: 1200, Height: 800},
			wantOK: true,
		},
		{
			name:   "on the external screen",
			saved:  desktop.Bounds{X: 2000, Y: -200, Width: 1440, Height: 900},
			want:   desktop.Placement{X: 2000, Y: -200, Width: 1440, Height: 900},
			wantOK: true,
		},
		{
			name:   "keeps maximised",
			saved:  desktop.Bounds{X: 100, Y: 80, Width: 1200, Height: 800, Maximised: true},
			want:   desktop.Placement{X: 100, Y: 80, Width: 1200, Height: 800, Maximised: true},
			wantOK: true,
		},
		{
			name:    "hanging off the edge is pulled back inside",
			saved:   desktop.Bounds{X: 1000, Y: 600, Width: 1200, Height: 800},
			screens: []desktop.Rect{laptop},
			want:    desktop.Placement{X: 312, Y: 145, Width: 1200, Height: 800},
			wantOK:  true,
		},
		{
			name:    "too big for the screen now is shrunk to it",
			saved:   desktop.Bounds{X: 0, Y: 0, Width: 3000, Height: 2000},
			screens: []desktop.Rect{laptop},
			want:    desktop.Placement{X: 0, Y: 25, Width: 1512, Height: 920},
			wantOK:  true,
		},
		{
			name:    "screen it was on is gone",
			saved:   desktop.Bounds{X: 2000, Y: -200, Width: 1440, Height: 900},
			screens: []desktop.Rect{laptop},
		},
		{
			name:    "barely visible is not enough",
			saved:   desktop.Bounds{X: 1480, Y: 900, Width: 1200, Height: 800},
			screens: []desktop.Rect{laptop},
		},
		{
			name:  "never saved",
			saved: desktop.Bounds{},
		},
		{
			name:  "nonsense size",
			saved: desktop.Bounds{X: 0, Y: 0, Width: 10, Height: 10},
		},
		{
			name:    "no screens reported",
			saved:   desktop.Bounds{X: 100, Y: 80, Width: 1200, Height: 800},
			screens: []desktop.Rect{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.screens
			if s == nil {
				s = screens
			}
			got, ok := desktop.PlaceWindow(tc.saved, s, minSize)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (placement %+v)", ok, tc.wantOK, got)
			}
			if ok && got != tc.want {
				t.Errorf("placement = %+v, want %+v", got, tc.want)
			}
		})
	}
}
