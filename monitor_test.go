package wienerlinien

import (
	"os"
	"testing"
	"time"
)

func TestParseMonitorResponseDecodesDepartures(t *testing.T) {
	body, err := os.ReadFile("testdata/monitor.json")
	if err != nil {
		t.Fatal(err)
	}

	monitorResponse, err := ParseMonitorResponse(body)
	if err != nil {
		t.Fatal(err)
	}

	monitor := monitorResponse.Data.Monitors[0]
	if stopID := monitor.LocationStop.Properties.Attributes.RBL; stopID != 1615 {
		t.Errorf("RBL = %d, want 1615", stopID)
	}

	departures := monitor.Lines[0].Departures.Departure
	if len(departures) != 2 {
		t.Fatalf("departures = %d, want 2", len(departures))
	}

	liveDeparture, plannedDeparture := departures[0], departures[1]
	expectedLiveTime := time.Date(2026, 12, 30, 23, 23, 6, 0, time.UTC)
	if liveTime := liveDeparture.DepartureTime.TimeReal; liveTime == nil || !liveTime.Equal(expectedLiveTime) {
		t.Errorf("live time = %v, want %v", liveTime, expectedLiveTime)
	}
	if liveTime := plannedDeparture.DepartureTime.TimeReal; liveTime != nil {
		t.Errorf("live time = %v, want nil", liveTime)
	}
	if destination := plannedDeparture.Vehicle.Towards; destination != "Wattmanngasse, Betriebsbhf. Speising" {
		t.Errorf("vehicle destination = %q", destination)
	}
}

func TestParseMonitorResponseRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"not JSON", "<html></html>"},
		{"timestamp with colon in offset", `{"message":{"serverTime":"2026-12-30T23:01:32.000+01:00"}}`},
		{"timestamp that is not a string", `{"message":{"serverTime":1}}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseMonitorResponse([]byte(test.body)); err == nil {
				t.Fatal("error = nil, want a decode error")
			}
		})
	}
}

func TestParseMonitorResponseAcceptsNullScheduledTime(t *testing.T) {
	body := `{"data":{"monitors":[{"lines":[{"departures":{"departure":[
		{"departureTime":{"timePlanned":null,"timeReal":"2026-12-30T23:58:23.000+0100","countdown":4}}
	]}}]}]}}`

	monitorResponse, err := ParseMonitorResponse([]byte(body))
	if err != nil {
		t.Fatal(err)
	}

	departureTime := monitorResponse.Data.Monitors[0].Lines[0].Departures.Departure[0].DepartureTime
	if departureTime.TimePlanned != nil {
		t.Errorf("scheduled time = %v, want nil", departureTime.TimePlanned)
	}
}
