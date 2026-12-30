package wienerlinien

import (
	"encoding/json"
	"fmt"
)

// MonitorResponse is the body that the monitor endpoint returns.
type MonitorResponse struct {
	Data    MonitorData `json:"data"`
	Message Message     `json:"message"`
}

// MonitorData holds the monitors of a response.
type MonitorData struct {
	Monitors []Monitor `json:"monitors"`
}

// Message is the API's status for the request.
type Message struct {
	Value       string  `json:"value"`
	MessageCode int     `json:"messageCode"`
	ServerTime  APITime `json:"serverTime"`
}

// Monitor holds the lines that depart from one platform of a stop.
type Monitor struct {
	LocationStop LocationStop `json:"locationStop"`
	Lines        []Line       `json:"lines"`
	Attributes   struct{}     `json:"attributes"`
}

// LocationStop is the stop of a monitor, as a GeoJSON feature.
type LocationStop struct {
	Type       string         `json:"type"`
	Geometry   Geometry       `json:"geometry"`
	Properties StopProperties `json:"properties"`
}

// Geometry is the position of a stop.
type Geometry struct {
	Type string `json:"type"`
	// Coordinates is longitude, then latitude.
	Coordinates []float64 `json:"coordinates"`
}

// StopProperties describes a stop.
type StopProperties struct {
	Name           string         `json:"name"`
	Title          string         `json:"title"`
	Municipality   string         `json:"municipality"`
	MunicipalityID int            `json:"municipalityId"`
	Type           string         `json:"type"`
	CoordinateName string         `json:"coordName"`
	Attributes     StopAttributes `json:"attributes"`
}

// StopAttributes holds the extra identifiers of a stop.
type StopAttributes struct {
	// RBL is the stop ID that GetTransitDataByStopID takes.
	RBL int `json:"rbl"`
}

// Line is one line in one direction, with its next departures.
type Line struct {
	Name              string     `json:"name"`
	Towards           string     `json:"towards"`
	Direction         string     `json:"direction"`
	Platform          string     `json:"platform"`
	DirectionID       string     `json:"richtungsId"`
	BarrierFree       bool       `json:"barrierFree"`
	RealtimeSupported bool       `json:"realtimeSupported"`
	TrafficJam        bool       `json:"trafficjam"`
	Departures        Departures `json:"departures"`
	Type              string     `json:"type"`
	LineID            int        `json:"lineId"`
}

// Departures wraps the departure array of a line.
type Departures struct {
	Departure []Departure `json:"departure"`
}

// Departure is one upcoming departure.
type Departure struct {
	DepartureTime DepartureTime `json:"departureTime"`
	Vehicle       Vehicle       `json:"vehicle"`
}

// DepartureTime says when a vehicle departs.
type DepartureTime struct {
	// TimePlanned is nil when the API gives no scheduled time.
	TimePlanned *APITime `json:"timePlanned"`
	// TimeReal is nil when the API gives no live time.
	TimeReal *APITime `json:"timeReal"`
	// Countdown is the number of minutes until departure. It follows TimeReal
	// when there is one.
	Countdown int `json:"countdown"`
}

// Vehicle describes one departing vehicle. Its destination can differ from the
// destination of its line.
type Vehicle struct {
	Name              string   `json:"name"`
	Towards           string   `json:"towards"`
	Direction         string   `json:"direction"`
	Platform          string   `json:"platform"`
	DirectionID       string   `json:"richtungsId"`
	BarrierFree       bool     `json:"barrierFree"`
	Cooling           bool     `json:"cooling"`
	RealtimeSupported bool     `json:"realtimeSupported"`
	TrafficJam        bool     `json:"trafficjam"`
	Type              string   `json:"type"`
	Attributes        struct{} `json:"attributes"`
	LineID            int      `json:"linienId"`
}

// ParseMonitorResponse decodes the body of a monitor request.
func ParseMonitorResponse(body []byte) (*MonitorResponse, error) {
	var response MonitorResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode monitor response: %w", err)
	}
	return &response, nil
}
