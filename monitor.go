package wienerlinien

import (
	"encoding/json"
	"fmt"
)

// MonitorResponse is the body that the monitor endpoint returns.
type MonitorResponse struct {
	// Data holds the departures.
	Data MonitorData `json:"data"`
	// Message says whether the request succeeded.
	Message Message `json:"message"`
}

// MonitorData holds the monitors of a response.
type MonitorData struct {
	// Monitors lists the monitors. One platform can have more than one.
	Monitors []Monitor `json:"monitors"`
}

// Message is the API's status for the request.
type Message struct {
	// Value describes the status, such as "OK".
	Value string `json:"value"`
	// MessageCode is the number of the status. 1 means success.
	MessageCode int `json:"messageCode"`
	// ServerTime is the time of the response.
	ServerTime APITime `json:"serverTime"`
}

// Monitor holds the lines that depart from one platform of a stop.
type Monitor struct {
	// LocationStop is the stop that the lines depart from.
	LocationStop LocationStop `json:"locationStop"`
	// Lines are the lines that depart from the stop.
	Lines []Line `json:"lines"`
	// Attributes is not filled by the API.
	Attributes struct{} `json:"attributes"`
}

// LocationStop is the stop of a monitor, as a GeoJSON feature.
type LocationStop struct {
	// Type is the GeoJSON type, such as "Feature".
	Type string `json:"type"`
	// Geometry is the position of the stop.
	Geometry Geometry `json:"geometry"`
	// Properties describes the stop.
	Properties StopProperties `json:"properties"`
}

// Geometry is the position of a stop.
type Geometry struct {
	// Type is the GeoJSON type, always "Point".
	Type string `json:"type"`
	// Coordinates is longitude, then latitude.
	Coordinates []float64 `json:"coordinates"`
}

// StopProperties describes a stop.
type StopProperties struct {
	// Name is the DIVA number of the station, not its name.
	Name string `json:"name"`
	// Title is the name of the station.
	Title string `json:"title"`
	// Municipality is the name of the city or town.
	Municipality string `json:"municipality"`
	// MunicipalityID is the number of the city or town.
	MunicipalityID int `json:"municipalityId"`
	// Type is the type of the location, always "stop".
	Type string `json:"type"`
	// CoordinateName is the coordinate system, always "WGS84".
	CoordinateName string `json:"coordName"`
	// Attributes holds the stop ID.
	Attributes StopAttributes `json:"attributes"`
}

// StopAttributes holds the extra identifiers of a stop.
type StopAttributes struct {
	// RBL is the stop ID that GetTransitDataByStopID takes.
	RBL int `json:"rbl"`
}

// Line is one line in one direction, with its next departures.
type Line struct {
	// Name is the name of the line, such as "13A".
	Name string `json:"name"`
	// Towards is the destination of the line.
	Towards string `json:"towards"`
	// Direction is "H" (outbound) or "R" (return).
	Direction string `json:"direction"`
	// Platform is the label of the platform, such as "1".
	Platform string `json:"platform"`
	// DirectionID identifies the direction.
	DirectionID string `json:"richtungsId"`
	// BarrierFree reports whether the vehicle suits passengers with reduced mobility.
	BarrierFree bool `json:"barrierFree"`
	// RealtimeSupported reports whether the line has live times in general.
	RealtimeSupported bool `json:"realtimeSupported"`
	// TrafficJam reports whether there is a traffic jam on the way to the stop.
	TrafficJam bool `json:"trafficjam"`
	// Departures are the next departures of the line.
	Departures Departures `json:"departures"`
	// Type is the type of vehicle, such as "ptTram".
	Type string `json:"type"`
	// LineID identifies the line.
	LineID int `json:"lineId"`
}

// Departures wraps the departure array of a line.
type Departures struct {
	// Departure lists the departures.
	Departure []Departure `json:"departure"`
}

// Departure is one upcoming departure.
type Departure struct {
	// DepartureTime says when the vehicle departs.
	DepartureTime DepartureTime `json:"departureTime"`
	// Vehicle describes the vehicle. The API can omit it when it matches the line.
	// Its fields are then empty, so use the fields of the Line.
	Vehicle Vehicle `json:"vehicle"`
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
	// Name is the name of the line, such as "13A".
	Name string `json:"name"`
	// Towards is the destination of the vehicle.
	Towards string `json:"towards"`
	// Direction is "H" (outbound) or "R" (return).
	Direction string `json:"direction"`
	// Platform is the label of the platform, such as "1".
	Platform string `json:"platform"`
	// DirectionID identifies the direction.
	DirectionID string `json:"richtungsId"`
	// BarrierFree reports whether the vehicle suits passengers with reduced mobility.
	BarrierFree bool `json:"barrierFree"`
	// Cooling reports whether the vehicle has air conditioning.
	Cooling bool `json:"cooling"`
	// RealtimeSupported reports whether the line has live times in general.
	RealtimeSupported bool `json:"realtimeSupported"`
	// TrafficJam reports whether there is a traffic jam on the way to the stop.
	TrafficJam bool `json:"trafficjam"`
	// Type is the type of vehicle, such as "ptTram".
	Type string `json:"type"`
	// Attributes is not decoded.
	Attributes struct{} `json:"attributes"`
	// LineID identifies the line.
	LineID int `json:"linienId"`
}

// ParseMonitorResponse decodes the body of a monitor request.
func ParseMonitorResponse(body []byte) (*MonitorResponse, error) {
	var response MonitorResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode monitor response: %w", err)
	}
	return &response, nil
}
