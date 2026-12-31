# wiener-linien-go-sdk

A Go client for the Wiener Linien realtime monitor API. It gets live departures
for public transport stops in Vienna. It also finds the DIVA numbers and stop IDs
that identify those stops.

## Requirements

- Go 1.27 or later
- Network access to `www.wienerlinien.at`

You do not need an API key.

## Quick start

From the project folder, run the example app:

```bash
go run ./examples/departures
```

It prints the next departures at Hofwiesengasse, first by DIVA number and then
by stop ID. This is a shortened example:

```
Hofwiesengasse, all platforms (DIVA 60200539):
56A to Maurer Hauptplatz: 22 min (scheduled 00:39, live 00:39, on time)
60 to Rodaun: 6 min (scheduled 00:21, live 00:23, +2 min)

Hofwiesengasse, direction Rodaun (stop ID 1615):
52 to Wattmanngasse, Betriebsbhf. Speising: 8 min (scheduled 00:27, live 00:25, -2 min)
60 to Rodaun: 38 min (scheduled 00:55, no live time)
```

The countdown follows the live time. The last value is the delay: `+` for late,
`-` for early, or `on time`. A line says when a scheduled or live time is
missing.

## Use the client in your project

```bash
go get github.com/thekhoo/wiener-linien-go-sdk
```

Then call the client. The package name is `wienerlinien`:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/thekhoo/wiener-linien-go-sdk"
)

func main() {
	client := wienerlinien.NewClient()
	ctx := context.Background()

	// By DIVA number: all platforms of Hofwiesengasse.
	stationResponse, err := client.GetTransitDataByDiva(ctx, "60200539")
	if err != nil {
		log.Fatal(err)
	}
	printDepartures(stationResponse)

	// By stop ID: only the platform towards Rodaun.
	platformResponse, err := client.GetTransitDataByStopID(ctx, "1615")
	if err != nil {
		log.Fatal(err)
	}
	printDepartures(platformResponse)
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
```

## Find your stop

The API uses two kinds of number:

| Number | German term | Meaning | Method that takes it |
|---|---|---|---|
| DIVA | Haltestelle | A whole station, such as `60200539` | `GetTransitDataByDiva` |
| Stop ID | Haltepunkt | One platform, such as `1615` | `GetTransitDataByStopID` |

One station can have many platforms:

```
Hofwiesengasse            DIVA 60200539
├── Stop ID 1615          (direction Rodaun)
├── Stop ID 1634
└── more stop IDs
```

### Look up numbers in your code

| Method | Returns |
|---|---|
| `GetStations` | All stations, each with its DIVA |
| `GetPlatforms` | All platforms, each with its stop ID and DIVA |
| `FindStationsByName` | The stations whose name contains your text |
| `FindPlatformsByName` | The platforms whose name contains your text |

```go
stations, err := client.FindStationsByName(ctx, "hofwiesen")
if err != nil {
	log.Fatal(err)
}
for _, station := range stations {
	fmt.Println(station.PlatformText, station.DIVA)
}
```

The fields of `Station` and `Platform` have the names of the CSV columns. The
station name is `Station.PlatformText`. The platform name is
`Platform.StopText`.

The search ignores case. To get the platforms of a station, call
`GetPlatforms` and keep the platforms with its DIVA.

Each call downloads a CSV file from Wiener Linien:
[stations](https://www.wienerlinien.at/ogd_realtime/doku/ogd/wienerlinien-ogd-haltestellen.csv)
or
[platforms](https://www.wienerlinien.at/ogd_realtime/doku/ogd/wienerlinien-ogd-haltepunkte.csv).
The client does not cache the files. Keep the result if you use it more than
one time.

### Gaps in the data

These counts are from 31 December 2026. The files can change.

- A station can have no platform, one platform or many platforms. 196 of 2,009
  stations have none.
- 534 of 5,125 platforms have no DIVA. `Platform.DIVA` is empty for them.
- Some platforms have no name or no position. `Longitude` and `Latitude` are
  `nil` when the position is unknown. Check for `nil` before you use them.
- A name is not unique. 22 station names belong to more than one DIVA, so a
  search returns a list.

**Tip:** [WL RBL/StopId Search](https://till.mabe.at/rbl/?line=160&station=44242)
is a community tool that shows the stop ID and the DIVA number of a stop. The
link shows Hofwiesengasse, direction Rodaun: stop ID `1615`, DIVA `60200539`.

## Behaviour

- Each request times out after 10 seconds. Cancel the `context.Context` to
  stop it earlier.
- A status other than 200 returns an error.
- `TimeReal` is `nil` when the API gives no live time. `TimePlanned` is `nil`
  when the API gives no scheduled time, for example on some U-Bahn departures.
  Check for `nil` before you use either one.
- The destination of a vehicle (`departure.Vehicle.Towards`) can differ from
  the destination of its line (`line.Towards`).
- The API documentation says that a departure can have no vehicle data when the
  vehicle matches its line. The fields of `departure.Vehicle` are then empty, so
  use the fields of the line.
- `GetTransitDataByDivaRaw` and `GetTransitDataByStopIDRaw` return the
  `*http.Response`. Check the status code and close the body.

## Development

```bash
go test ./...   # run the tests
go vet ./...    # check for common mistakes
gofmt -l .      # list files that need formatting
make run        # run the example app
```

The tests use a local fake server, so they do not call the real API.

| Path | Contents |
|---|---|
| Root folder | The client and the response types |
| `examples/departures` | The example app |

The pull request workflow checks the commit messages, the formatting,
`go vet` and the tests. A second workflow checks the pull request title.

## Commit messages and releases

Each commit message must use the
[Conventional Commits](https://www.conventionalcommits.org) format:
`type: description`. Each pull request title must use the same format, for
example `feat: add a stop search`. The workflows reject other formats.

Use a squash merge. The pull request title becomes the commit message on
`main`. `release-please` does not read the commits in the branch. Give the title
the type of the most important change. For a breaking change, add `!` after the
type.

External contributors: your pull request needs one approval before it can merge.

Before version 1.0.0, the version changes like this:

| Title type | Version change | Use for |
|---|---|---|
| `fix:` | Patch (0.1.0 to 0.1.1) | A bug fix that keeps the public API |
| `feat:` | Minor (0.1.0 to 0.2.0) | A new feature that keeps existing behaviour |
| `feat!:` or `fix!:` | Minor (0.1.0 to 0.2.0) | A change that breaks existing users |
| `docs:`, `chore:`, `test:`, `ci:`, `refactor:` | None | Changes that do not affect users of the client |

The release process uses these steps:

1. You merge a pull request to `main`.
2. The `release-please` workflow opens or updates a release pull request. That
   pull request holds the next version and the changelog.
3. GitHub merges the release pull request when the required checks pass.
4. The workflow creates the Git tag (for example `v0.2.0`) and the GitHub
   release.

If a check fails, the release pull request stays open. Fix the cause in another
pull request.

After each release, the `publish-go-docs` workflow asks the Go proxy for the new
version, so that
[pkg.go.dev](https://pkg.go.dev/github.com/thekhoo/wiener-linien-go-sdk) can show
its documentation. The proxy keeps each version permanently. To correct
a released version, release a new one.

The release workflow is the shared
[`github-tag-release`](https://github.com/thekhoo/github-actions-shared/blob/main/docs/github-tag-release.md)
workflow. It needs these settings:

- The release GitHub App is installed on the repository.
- The variable `RELEASE_APP_ID` and the secret `RELEASE_APP_PRIVATE_KEY` are set.
- **Allow auto-merge** is on.
- A ruleset on `main` requires the checks `Go checks`, `Conventional commits` and
  `Conventional pull request title`. Without it, the release pull request can
  merge before the checks finish.
- The release GitHub App is not on the bypass list of that ruleset. With the
  bypass, the release pull request can merge before the checks finish.

To use a specific version of the client, name its tag:

```bash
go get github.com/thekhoo/wiener-linien-go-sdk@v0.2.0
```

To release version 1.0.0, add the footer `Release-As: 1.0.0` to the extended
description when you squash and merge.

Before you release version 2.0.0, add `/v2` to the module path in `go.mod` and
in all imports. Also add `/v2` to `MODULE_PATH` in
`.github/workflows/publish-go-docs.yml`. Go requires this for major version 2
and higher.

## License

[MIT](LICENSE)
