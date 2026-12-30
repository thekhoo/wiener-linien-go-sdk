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
