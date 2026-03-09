package cycletask

import "context"

// StatusService handles communication with the public status endpoints of the
// CycleTask API. These endpoints do not require authentication.
type StatusService struct {
	client *httpClient
}

// incidentsWrapper unwraps the incidents list response.
type incidentsWrapper struct {
	Incidents []Incident `json:"incidents"`
}

// Get retrieves the current service status. No authentication required.
func (s *StatusService) Get(ctx context.Context) (*StatusInfo, error) {
	var resp StatusInfo
	if err := s.client.get(ctx, "/status", nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Uptime retrieves uptime statistics. No authentication required.
func (s *StatusService) Uptime(ctx context.Context) (*UptimeInfo, error) {
	var resp UptimeInfo
	if err := s.client.get(ctx, "/status/uptime", nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Incidents retrieves a list of service incidents. No authentication required.
func (s *StatusService) Incidents(ctx context.Context) ([]Incident, error) {
	var resp incidentsWrapper
	if err := s.client.get(ctx, "/status/incidents", nil, &resp, false); err != nil {
		return nil, err
	}
	return resp.Incidents, nil
}
