package engine

import (
	"testing"
	"time"
)

func TestPressureAndCooldown(t *testing.T) {
	var g governor
	start := time.Now()
	for _, r := range [][4]int{{0, 69, 0, 0}, {1, 70, 20, 20}, {60, 99, 0, 0}, {61, 85, 20, 50}, {121, 84, 20, 20}} {
		p, n := g.plan(start.Add(time.Duration(r[0])*time.Second), uint64(r[1]), 100)
		if p != r[2] || n != r[3] {
			t.Fatal(r, p, n)
		}
	}
	for range 1000 {
		if d := sweepDelay(); d < 285*time.Second || d > 315*time.Second {
			t.Fatal(d)
		}
	}
}
