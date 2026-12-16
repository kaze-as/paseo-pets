package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestMiniLifetime(t *testing.T) {
	for _, tc := range []struct {
		prev, next State
		want       time.Duration
		refresh    bool
	}{
		{"", Idle, 0, true},
		{"", Working, staleAfter, true},
		{"", Waiting, staleAfter, true},
		{Working, Waiting, staleAfter, true},
		{Working, Done, 10 * time.Second, true},
		{Working, Failed, 30 * time.Second, true},
		{Done, Done, 0, false},
		{Failed, Failed, 0, false},
		{"", Done, 0, false},
		{"", Failed, 0, false},
		{Done, Working, staleAfter, true},
		{Failed, Waiting, staleAfter, true},
		{Working, Idle, 0, true},
	} {
		var p *pet
		if tc.prev != "" {
			p = &pet{reported: tc.prev}
		}
		if d, refresh := miniLifetime(tc.next, p); d != tc.want || refresh != tc.refresh {
			t.Errorf("%q -> %q: got (%v, %v), want (%v, %v)", tc.prev, tc.next, d, refresh, tc.want, tc.refresh)
		}
	}
}

func TestMiniExpiryAcrossTurns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &pet{reported: Working}
		queue := make(chan func(), 2)
		closed := 0
		report := func(st State) {
			if d, refresh := miniLifetime(st, p); refresh {
				p.expireAfter(d, func(f func()) { queue <- f }, func() { closed++ })
				p.reported = st
			}
		}
		report(Done)
		time.Sleep(9 * time.Second)
		if len(queue) != 0 {
			t.Fatal("closed early")
		}
		report(Done)
		time.Sleep(time.Second)
		synctest.Wait()
		if len(queue) != 1 {
			t.Fatal("duplicate result extended countdown")
		}
		report(Working)
		(<-queue)() // 前一輪已排進 UI 佇列的回呼
		if closed != 0 {
			t.Fatal("previous turn closed new work")
		}
		report(Failed)
		time.Sleep(20 * time.Second)
		report(Waiting)
		time.Sleep(11 * time.Second)
		if len(queue) != 0 {
			t.Fatal("waiting did not cancel countdown")
		}
		report(Failed)
		time.Sleep(30 * time.Second)
		synctest.Wait()
		if len(queue) != 1 {
			t.Fatal("missing failure timeout")
		}
		(<-queue)()
		if closed != 1 {
			t.Fatal("expected exactly one close")
		}
	})
}
