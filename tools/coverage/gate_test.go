package main

import "testing"

func TestExactThreshold(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		covered   int64
		total     int64
		threshold int64
		want      bool
	}{
		{"empty", 0, 0, 90, false},
		{"core boundary", 9000, 10000, 90, true},
		{"core rounding", 8995, 10000, 90, false},
		{"go boundary", 8000, 10000, 80, true},
		{"go rounding", 7995, 10000, 80, false},
		{"zero", 0, 100, 80, false},
		{"negative", -1, 100, 80, false},
		{"invalid", 101, 100, 80, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := meetsThreshold(test.covered, test.total, test.threshold); got != test.want {
				t.Errorf("meetsThreshold = %t; want %t", got, test.want)
			}
		})
	}
}
