package wienerlinien

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const okResponseBody = `{"data":{"monitors":[]},"message":{"value":"OK","messageCode":1,"serverTime":"2026-12-30T23:01:32.000+0100"}}`

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := NewClient()
	client.baseURL = server.URL
	return client
}

func TestMonitorRequestsSendEscapedQuery(t *testing.T) {
	var receivedQuery string
	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		receivedQuery = request.URL.RawQuery
		io.WriteString(writer, okResponseBody)
	})

	tests := []struct {
		name          string
		fetch         func(context.Context, string) (*MonitorResponse, error)
		expectedQuery string
	}{
		{"by stop ID", client.GetTransitDataByStopID, "stopId=1+%262"},
		{"by DIVA", client.GetTransitDataByDiva, "diva=1+%262"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response, err := test.fetch(t.Context(), "1 &2")
			if err != nil {
				t.Fatal(err)
			}
			if receivedQuery != test.expectedQuery {
				t.Errorf("query = %q, want %q", receivedQuery, test.expectedQuery)
			}
			if response.Message.Value != "OK" {
				t.Errorf("message = %q, want OK", response.Message.Value)
			}
		})
	}
}

func TestMonitorRequestRejectsUnexpectedStatus(t *testing.T) {
	client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
		io.WriteString(writer, okResponseBody)
	})

	_, err := client.GetTransitDataByDiva(t.Context(), "60200539")

	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("error = %v, want one that names status 500", err)
	}
}

func TestMonitorRequestStopsWhenContextIsCancelled(t *testing.T) {
	client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		io.WriteString(writer, okResponseBody)
	})
	cancelledContext, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := client.GetTransitDataByDiva(cancelledContext, "60200539")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestRawMonitorRequestsReturnUnparsedBody(t *testing.T) {
	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		io.WriteString(writer, request.URL.RawQuery)
	})

	tests := []struct {
		name         string
		fetch        func(context.Context, string) (*http.Response, error)
		stopIDOrDiva string
		expectedBody string
	}{
		{"by stop ID", client.GetTransitDataByStopIDRaw, "1615", "stopId=1615"},
		{"by DIVA", client.GetTransitDataByDivaRaw, "60200539", "diva=60200539"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response, err := test.fetch(t.Context(), test.stopIDOrDiva)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()

			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != test.expectedBody {
				t.Errorf("body = %q, want %q", body, test.expectedBody)
			}
		})
	}
}
