package wienerlinien

import (
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// newOpenDataTestClient serves the sample CSV files under their real file names.
func newOpenDataTestClient(t *testing.T) *Client {
	t.Helper()
	sampleFiles := map[string]string{
		"/wienerlinien-ogd-haltestellen.csv": "testdata/stations.csv",
		"/wienerlinien-ogd-haltepunkte.csv":  "testdata/platforms.csv",
	}
	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, sampleFiles[request.URL.Path])
	})
	client.openDataURL = client.baseURL
	return client
}

func TestGetStationsReturnsEveryStation(t *testing.T) {
	stations, err := newOpenDataTestClient(t).GetStations(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	longitude, latitude := 16.2872287, 48.1701586
	expectedFirstStation := Station{
		DIVA: "60200539", PlatformText: "Hofwiesengasse",
		Municipality: "Wien", MunicipalityID: "49000001",
		Longitude: &longitude, Latitude: &latitude,
	}
	if len(stations) != 3 || !reflect.DeepEqual(stations[0], expectedFirstStation) {
		t.Errorf("stations = %+v, want 3 that start with %+v", stations, expectedFirstStation)
	}
}

func TestGetPlatformsKeepsPlatformsWithoutDIVA(t *testing.T) {
	platforms, err := newOpenDataTestClient(t).GetPlatforms(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	expectedPlatformWithoutDIVA := Platform{StopID: "26", StopText: "Praterstern S U"}
	if len(platforms) != 3 || !slices.Contains(platforms, expectedPlatformWithoutDIVA) {
		t.Errorf("platforms = %+v, want 3 that include %+v", platforms, expectedPlatformWithoutDIVA)
	}
}

func TestGetStationsLeavesUnknownCoordinateNil(t *testing.T) {
	tests := []struct {
		name         string
		longitude    string
		latitude     string
		hasLongitude bool
		hasLatitude  bool
	}{
		{"both empty", "", "", false, false},
		{"longitude empty", "", "48.1", false, true},
		{"latitude empty", "16.2", "", true, false},
		{"both zero", "0000000000", "0000000000", false, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
				io.WriteString(writer, "DIVA;PlatformText;Municipality;MunicipalityID;Longitude;Latitude\n"+
					"1;A;Wien;1;"+test.longitude+";"+test.latitude+"\n")
			})
			client.openDataURL = client.baseURL

			stations, err := client.GetStations(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(stations) != 1 ||
				(stations[0].Longitude != nil) != test.hasLongitude ||
				(stations[0].Latitude != nil) != test.hasLatitude {
				t.Errorf("stations = %+v, want 1 with longitude %t and latitude %t",
					stations, test.hasLongitude, test.hasLatitude)
			}
		})
	}
}

func TestOpenDataRequestRejectsBadResponses(t *testing.T) {
	tests := []struct {
		name          string
		status        int
		body          string
		expectedError string
	}{
		{"unexpected status", http.StatusNotFound, "", "404"},
		{"missing column", http.StatusOK, "DIVA;Municipality\n", "PlatformText"},
		{"bad coordinate", http.StatusOK, "DIVA;PlatformText;Municipality;MunicipalityID;Longitude;Latitude\n1;A;Wien;1;east;48\n", "east"},
		{"empty body", http.StatusOK, "", "header"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(test.status)
				io.WriteString(writer, test.body)
			})
			client.openDataURL = client.baseURL

			_, err := client.GetStations(t.Context())

			if err == nil || !strings.Contains(err.Error(), test.expectedError) {
				t.Fatalf("error = %v, want one that names %q", err, test.expectedError)
			}
		})
	}
}

func TestFindByNameMatchesPartOfNameInAnyCase(t *testing.T) {
	client := newOpenDataTestClient(t)

	tests := []struct {
		name            string
		searchText      string
		expectedDIVAs   []string
		expectedStopIDs []string
	}{
		{"part of a name", "WIESEN", []string{"60200539"}, []string{"1615", "1634"}},
		{"shared name", "berggasse", []string{"60200122", "60204859"}, nil},
		{"platform without station", "praterstern", nil, []string{"26"}},
		{"no match", "Stephansplatz", nil, nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stations, err := client.FindStationsByName(t.Context(), test.searchText)
			if err != nil {
				t.Fatal(err)
			}
			platforms, err := client.FindPlatformsByName(t.Context(), test.searchText)
			if err != nil {
				t.Fatal(err)
			}

			var divas, stopIDs []string
			for _, station := range stations {
				divas = append(divas, station.DIVA)
			}
			for _, platform := range platforms {
				stopIDs = append(stopIDs, platform.StopID)
			}
			if !slices.Equal(divas, test.expectedDIVAs) {
				t.Errorf("DIVAs = %v, want %v", divas, test.expectedDIVAs)
			}
			if !slices.Equal(stopIDs, test.expectedStopIDs) {
				t.Errorf("stop IDs = %v, want %v", stopIDs, test.expectedStopIDs)
			}
		})
	}
}
