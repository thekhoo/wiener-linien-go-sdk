package wienerlinien

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

const openDataURL = "https://www.wienerlinien.at/ogd_realtime/doku/ogd"

const (
	stationsFileName  = "wienerlinien-ogd-haltestellen.csv"
	platformsFileName = "wienerlinien-ogd-haltepunkte.csv"
)

// Coordinates is a position in decimal degrees.
type Coordinates struct {
	Longitude float64
	Latitude  float64
}

// Station is a whole station ("Haltestelle" in German).
type Station struct {
	// DIVA is the number that GetTransitDataByDiva takes.
	DIVA           string
	Name           string
	Municipality   string
	MunicipalityID string
	// Position is nil when the position is unknown.
	Position *Coordinates
}

// Platform is one boarding point ("Haltepunkt" in German). Name, Municipality
// and MunicipalityID are empty for some platforms.
type Platform struct {
	// StopID is the number that GetTransitDataByStopID takes.
	StopID string
	// DIVA is the station of the platform. It is empty for some platforms.
	DIVA           string
	Name           string
	Municipality   string
	MunicipalityID string
	// Position is nil when the position is unknown.
	Position *Coordinates
}

// GetStations downloads and returns all stations.
func (c *Client) GetStations(ctx context.Context) ([]Station, error) {
	rows, err := c.fetchOpenDataRows(ctx, stationsFileName,
		"DIVA", "PlatformText", "Municipality", "MunicipalityID", "Longitude", "Latitude")
	if err != nil {
		return nil, fmt.Errorf("get stations: %w", err)
	}

	stations := make([]Station, 0, len(rows))
	for _, row := range rows {
		position, err := parsePosition(row["Longitude"], row["Latitude"])
		if err != nil {
			return nil, fmt.Errorf("get stations: DIVA %s: %w", row["DIVA"], err)
		}
		stations = append(stations, Station{
			DIVA:           row["DIVA"],
			Name:           row["PlatformText"],
			Municipality:   row["Municipality"],
			MunicipalityID: row["MunicipalityID"],
			Position:       position,
		})
	}
	return stations, nil
}

// FindStationsByName returns the stations whose name contains searchText,
// ignoring case. An empty searchText matches every station. Each call downloads
// all stations.
func (c *Client) FindStationsByName(ctx context.Context, searchText string) ([]Station, error) {
	stations, err := c.GetStations(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(stations, func(station Station) bool {
		return !containsIgnoringCase(station.Name, searchText)
	}), nil
}

// GetPlatforms downloads and returns all platforms.
func (c *Client) GetPlatforms(ctx context.Context) ([]Platform, error) {
	rows, err := c.fetchOpenDataRows(ctx, platformsFileName,
		"StopID", "DIVA", "StopText", "Municipality", "MunicipalityID", "Longitude", "Latitude")
	if err != nil {
		return nil, fmt.Errorf("get platforms: %w", err)
	}

	platforms := make([]Platform, 0, len(rows))
	for _, row := range rows {
		position, err := parsePosition(row["Longitude"], row["Latitude"])
		if err != nil {
			return nil, fmt.Errorf("get platforms: stop ID %s: %w", row["StopID"], err)
		}
		platforms = append(platforms, Platform{
			StopID:         row["StopID"],
			DIVA:           row["DIVA"],
			Name:           row["StopText"],
			Municipality:   row["Municipality"],
			MunicipalityID: row["MunicipalityID"],
			Position:       position,
		})
	}
	return platforms, nil
}

// FindPlatformsByName returns the platforms whose name contains searchText,
// ignoring case. An empty searchText matches every platform. Each call downloads
// all platforms.
func (c *Client) FindPlatformsByName(ctx context.Context, searchText string) ([]Platform, error) {
	platforms, err := c.GetPlatforms(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(platforms, func(platform Platform) bool {
		return !containsIgnoringCase(platform.Name, searchText)
	}), nil
}

// fetchOpenDataRows returns each row of a CSV file as a map from column name to
// value. The maps hold only the required columns.
func (c *Client) fetchOpenDataRows(ctx context.Context, fileName string, requiredColumns ...string) ([]map[string]string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.openDataURL+"/"+fileName, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", response.Status)
	}
	return parseSemicolonCSV(response.Body, requiredColumns)
}

func parseSemicolonCSV(body io.Reader, requiredColumns []string) ([]map[string]string, error) {
	reader := csv.NewReader(body)
	reader.Comma = ';'

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}
	columnIndexes := make(map[string]int, len(header))
	for index, column := range header {
		columnIndexes[column] = index
	}
	for _, column := range requiredColumns {
		if _, found := columnIndexes[column]; !found {
			return nil, fmt.Errorf("CSV has no column %q", column)
		}
	}

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read CSV rows: %w", err)
	}
	rows := make([]map[string]string, len(records))
	for rowIndex, record := range records {
		rows[rowIndex] = make(map[string]string, len(requiredColumns))
		for _, column := range requiredColumns {
			rows[rowIndex][column] = record[columnIndexes[column]]
		}
	}
	return rows, nil
}

// parsePosition returns nil when a value is empty or both are 0. The files use
// 0, 0 for an unknown position.
func parsePosition(rawLongitude, rawLatitude string) (*Coordinates, error) {
	if rawLongitude == "" || rawLatitude == "" {
		return nil, nil
	}
	longitude, err := strconv.ParseFloat(rawLongitude, 64)
	if err != nil {
		return nil, fmt.Errorf("parse longitude: %w", err)
	}
	latitude, err := strconv.ParseFloat(rawLatitude, 64)
	if err != nil {
		return nil, fmt.Errorf("parse latitude: %w", err)
	}
	if longitude == 0 && latitude == 0 {
		return nil, nil
	}
	return &Coordinates{Longitude: longitude, Latitude: latitude}, nil
}

func containsIgnoringCase(text, searchText string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(searchText))
}
