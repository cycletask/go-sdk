package cycletask

import (
	"context"
	"net/url"
	"strconv"
)

// StatsService handles communication with the statistics endpoints of the
// CycleTask API.
type StatsService struct {
	client *httpClient
}

// statsOverviewWrapper unwraps the overview response.
type statsOverviewWrapper struct {
	Stats StatsOverview `json:"stats"`
}

// chartWrapper unwraps the chart response.
type chartWrapper struct {
	Data []ChartDataPoint `json:"data"`
}

// Overview retrieves aggregate forwarding statistics.
func (s *StatsService) Overview(ctx context.Context) (*StatsOverview, error) {
	var resp statsOverviewWrapper
	if err := s.client.get(ctx, "/stats/overview", nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp.Stats, nil
}

// Chart retrieves chart data for forwarding activity over the given number of days.
// Pass nil for params to use the API default.
func (s *StatsService) Chart(ctx context.Context, params *ChartParams) ([]ChartDataPoint, error) {
	q := url.Values{}
	if params != nil && params.Days > 0 {
		q.Set("days", strconv.Itoa(params.Days))
	}

	var resp chartWrapper
	if err := s.client.get(ctx, "/stats/chart", q, &resp, true); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Logs retrieves a paginated list of all forwarding logs. Pass nil for params to use defaults.
func (s *StatsService) Logs(ctx context.Context, params *ListLogsParams) (*PaginatedResponse[ForwardLog], error) {
	q := url.Values{}
	if params != nil {
		if params.Page > 0 {
			q.Set("page", strconv.Itoa(params.Page))
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Status != "" {
			q.Set("status", params.Status)
		}
		if params.Search != "" {
			q.Set("search", params.Search)
		}
	}

	var resp PaginatedResponse[ForwardLog]
	if err := s.client.get(ctx, "/stats/logs", q, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
