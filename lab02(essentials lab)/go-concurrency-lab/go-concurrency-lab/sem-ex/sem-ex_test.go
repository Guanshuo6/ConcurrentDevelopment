package main

import "testing"

func TestCollatzSteps(t *testing.T) {
	cases := []struct{ input, want int }{{1, 0}, {2, 1}, {3, 7}, {6, 8}, {27, 111}, {64, 6}}
	for _, c := range cases {
		if got := collatzSteps(c.input); got != c.want {
			t.Errorf("collatzSteps(%d) = %d, want %d", c.input, got, c.want)
		}
	}
}
