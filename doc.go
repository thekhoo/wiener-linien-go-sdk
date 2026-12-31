// Package wienerlinien is a client for the Wiener Linien realtime monitor API.
// It gets live departures for public transport stops in Vienna.
//
// Create a [Client] with [NewClient]. Then get departures for a whole station
// with [Client.GetTransitDataByDiva], or for one platform with
// [Client.GetTransitDataByStopID].
//
// To find a DIVA by station name, use [Client.FindStationsByName]. To find a
// stop ID by platform name, use [Client.FindPlatformsByName].
package wienerlinien
