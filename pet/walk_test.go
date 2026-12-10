package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestWalkTarget(t *testing.T) {
	from := mygo.Point{X: 50, Y: 50}
	low, high := mygo.Point{}, mygo.Point{X: 100, Y: 100}
	for _, tt := range []struct {
		name          string
		dx, dy        float64
		dist, minimum float64
		want          mygo.Point
		ok            bool
	}{
		{"left", -1, 0, 30, 20, mygo.Point{X: 20, Y: 50}, true},
		{"up", 0, -1, 30, 20, mygo.Point{X: 50, Y: 20}, true},
		{"down", 0, 1, 30, 20, mygo.Point{X: 50, Y: 80}, true},
		{"diagonal distance", 1, 1, 30, 20, mygo.Point{X: 71, Y: 71}, true},
		{"diagonal clipped at edge", -1, 1, 100, 20, mygo.Point{X: 0, Y: 100}, true},
		{"not enough space", 0, 1, 90, 60, mygo.Point{}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := walkTarget(from, low, high, tt.dx, tt.dy, tt.dist, tt.minimum)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("walkTarget = %v, %v, want %v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
	if mid := walkPosition(from, mygo.Point{X: 20, Y: 90}, 0.5); mid != (mygo.Point{X: 35, Y: 70}) {
		t.Fatalf("diagonal midpoint = %v", mid)
	}
}
