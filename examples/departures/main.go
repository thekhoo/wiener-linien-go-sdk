// Departures prints the next departures at Hofwiesengasse, first for the whole
// station and then for one platform.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/thekhoo/wiener-linien-go-sdk"
)

const (
	hofwiesengasseDiva         = "60200539"
	hofwiesengasseRodaunStopID = "1615"
)

func main() {
	client := wienerlinien.NewClient()
	ctx := context.Background()

	stationResponse, err := client.GetTransitDataByDiva(ctx, hofwiesengasseDiva)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Hofwiesengasse, all platforms (DIVA " + hofwiesengasseDiva + "):")
	printDepartures(stationResponse)

	platformResponse, err := client.GetTransitDataByStopID(ctx, hofwiesengasseRodaunStopID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("\nHofwiesengasse, direction Rodaun (stop ID " + hofwiesengasseRodaunStopID + "):")
	printDepartures(platformResponse)
}

func printDepartures(monitorResponse *wienerlinien.MonitorResponse) {
	for _, monitor := range monitorResponse.Data.Monitors {
		for _, line := range monitor.Lines {
			for _, departure := range line.Departures.Departure {
				fmt.Printf("%s to %s: %d min (%s)\n", line.Name, departure.Vehicle.Towards,
					departure.DepartureTime.Countdown, formatTimes(departure.DepartureTime))
			}
		}
	}
}

// formatTimes describes the scheduled and live times of a departure, and the
// delay between them in minutes.
func formatTimes(departureTime wienerlinien.DepartureTime) string {
	const clockLayout = "15:04"
	scheduled, live := departureTime.TimePlanned, departureTime.TimeReal

	switch {
	case scheduled == nil && live == nil:
		return "no times"
	case scheduled == nil:
		return fmt.Sprintf("live %s, no scheduled time", live.Format(clockLayout))
	case live == nil:
		return fmt.Sprintf("scheduled %s, no live time", scheduled.Format(clockLayout))
	}

	// Compare whole minutes, so that the delay agrees with the times shown.
	delay := live.Truncate(time.Minute).Sub(scheduled.Truncate(time.Minute))
	delayText := "on time"
	if delay != 0 {
		delayText = fmt.Sprintf("%+d min", int(delay.Minutes()))
	}
	return fmt.Sprintf("scheduled %s, live %s, %s",
		scheduled.Format(clockLayout), live.Format(clockLayout), delayText)
}
