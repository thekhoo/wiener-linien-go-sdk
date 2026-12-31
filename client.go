package wienerlinien

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// BaseURL is the URL of the realtime monitor endpoint.
const BaseURL = "https://www.wienerlinien.at/ogd_realtime/monitor"

const requestTimeout = 10 * time.Second

// Client calls the Wiener Linien realtime monitor API and downloads the station
// and platform lists.
type Client struct {
	httpClient  *http.Client
	baseURL     string
	openDataURL string
}

// NewClient returns a client whose requests time out after 10 seconds.
func NewClient() *Client {
	return &Client{
		httpClient:  &http.Client{Timeout: requestTimeout},
		baseURL:     BaseURL,
		openDataURL: openDataURL,
	}
}

// GetTransitDataByStopID returns the departures for a stop ID.
func (c *Client) GetTransitDataByStopID(ctx context.Context, stopID string) (*MonitorResponse, error) {
	return c.fetchMonitorResponse(ctx, url.Values{"stopId": {stopID}})
}

// GetTransitDataByDiva returns the departures for a DIVA station number.
func (c *Client) GetTransitDataByDiva(ctx context.Context, diva string) (*MonitorResponse, error) {
	return c.fetchMonitorResponse(ctx, url.Values{"diva": {diva}})
}

// GetTransitDataByStopIDRaw returns the unparsed response for a stop ID.
// The caller must close the response body and check the status code.
func (c *Client) GetTransitDataByStopIDRaw(ctx context.Context, stopID string) (*http.Response, error) {
	return c.requestTransitData(ctx, url.Values{"stopId": {stopID}})
}

// GetTransitDataByDivaRaw returns the unparsed response for a DIVA station number.
// The caller must close the response body and check the status code.
func (c *Client) GetTransitDataByDivaRaw(ctx context.Context, diva string) (*http.Response, error) {
	return c.requestTransitData(ctx, url.Values{"diva": {diva}})
}

func (c *Client) requestTransitData(ctx context.Context, query url.Values) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("build monitor request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send monitor request: %w", err)
	}
	return response, nil
}

func (c *Client) fetchMonitorResponse(ctx context.Context, query url.Values) (*MonitorResponse, error) {
	response, err := c.requestTransitData(ctx, query)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("monitor request: unexpected status %s", response.Status)
	}

	rawBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read monitor response: %w", err)
	}
	return ParseMonitorResponse(rawBody)
}
