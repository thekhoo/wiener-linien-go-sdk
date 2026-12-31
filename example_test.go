package wienerlinien_test

import (
	"context"
	"fmt"
	"log"

	"github.com/thekhoo/wiener-linien-go-sdk"
)

// Use a DIVA number to get the departures from all platforms of a station.
func ExampleClient_GetTransitDataByDiva() {
	client := wienerlinien.NewClient()

	// Hofwiesengasse
	monitorResponse, err := client.GetTransitDataByDiva(context.Background(), "60200539")
	if err != nil {
		log.Fatal(err)
	}
	printDepartures(monitorResponse)
}

// Use a stop ID to get the departures from one platform.
func ExampleClient_GetTransitDataByStopID() {
	client := wienerlinien.NewClient()

	// Hofwiesengasse, direction Rodaun
	monitorResponse, err := client.GetTransitDataByStopID(context.Background(), "1615")
	if err != nil {
		log.Fatal(err)
	}
	printDepartures(monitorResponse)
}

// List every station with its DIVA number.
func ExampleClient_GetStations() {
	client := wienerlinien.NewClient()

	stations, err := client.GetStations(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, station := range stations {
		fmt.Println(station.DIVA, station.PlatformText)
	}
}

// Get the platforms of one station. Keep the platforms that have its DIVA number.
func ExampleClient_GetPlatforms() {
	client := wienerlinien.NewClient()

	platforms, err := client.GetPlatforms(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, platform := range platforms {
		// Hofwiesengasse
		if platform.DIVA == "60200539" {
			fmt.Println(platform.StopID, platform.StopText)
		}
	}
}

// Find the DIVA number of a station from a part of its name.
func ExampleClient_FindStationsByName() {
	client := wienerlinien.NewClient()

	stations, err := client.FindStationsByName(context.Background(), "hofwiesen")
	if err != nil {
		log.Fatal(err)
	}
	for _, station := range stations {
		fmt.Println(station.DIVA, station.PlatformText)
	}
}

// Find the stop IDs of platforms from a part of their name.
func ExampleClient_FindPlatformsByName() {
	client := wienerlinien.NewClient()

	platforms, err := client.FindPlatformsByName(context.Background(), "hofwiesen")
	if err != nil {
		log.Fatal(err)
	}
	for _, platform := range platforms {
		// Not every platform has a position.
		if platform.Latitude != nil && platform.Longitude != nil {
			fmt.Println(platform.StopID, *platform.Latitude, *platform.Longitude)
		}
	}
}

func printDepartures(monitorResponse *wienerlinien.MonitorResponse) {
	for _, monitor := range monitorResponse.Data.Monitors {
		for _, line := range monitor.Lines {
			for _, departure := range line.Departures.Departure {
				fmt.Printf("%s to %s: %d min\n",
					line.Name, departure.Vehicle.Towards, departure.DepartureTime.Countdown)
			}
		}
	}
}
