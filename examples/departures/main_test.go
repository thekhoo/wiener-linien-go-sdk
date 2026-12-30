package main

import (
	"testing"
	"time"

	"github.com/thekhoo/wiener-linien-go-sdk"
)

func clockTime(minute, second int) *wienerlinien.APITime {
	return &wienerlinien.APITime{Time: time.Date(2026, 12, 30, 23, minute, second, 0, time.UTC)}
}

func TestFormatDepartureTimes(t *testing.T) {
	tests := []struct {
		name      string
		scheduled *wienerlinien.APITime
		live      *wienerlinien.APITime
		want      string
	}{
		{"late", clockTime(11, 0), clockTime(14, 0), "scheduled 23:11, live 23:14, +3 min"},
		{"early", clockTime(11, 0), clockTime(9, 0), "scheduled 23:11, live 23:09, -2 min"},
		{"same minute", clockTime(11, 30), clockTime(11, 27), "scheduled 23:11, live 23:11, on time"},
		{"next minute", clockTime(11, 50), clockTime(12, 10), "scheduled 23:11, live 23:12, +1 min"},
		{"no live time", clockTime(11, 0), nil, "scheduled 23:11, no live time"},
		{"no scheduled time", nil, clockTime(14, 0), "live 23:14, no scheduled time"},
		{"no times", nil, nil, "no times"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := formatTimes(wienerlinien.DepartureTime{TimePlanned: test.scheduled, TimeReal: test.live})
			if got != test.want {
				t.Errorf("formatTimes() = %q, want %q", got, test.want)
			}
		})
	}
}
