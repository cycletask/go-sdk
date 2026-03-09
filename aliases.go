package cycletask

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// AliasesService handles communication with the alias-related endpoints of the
// CycleTask API.
type AliasesService struct {
	client *httpClient
}

// aliasWrapper is used to unwrap single-object API responses.
type aliasWrapper struct {
	Alias Alias `json:"alias"`
}

// List retrieves a paginated list of aliases. Pass nil for params to use defaults.
func (s *AliasesService) List(ctx context.Context, params *ListAliasesParams) (*PaginatedResponse[Alias], error) {
	q := url.Values{}
	if params != nil {
		if params.Page > 0 {
			q.Set("page", strconv.Itoa(params.Page))
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Search != "" {
			q.Set("search", params.Search)
		}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if params.Status != "" {
			q.Set("status", params.Status)
		}
		if params.Sort != "" {
			q.Set("sort", params.Sort)
		}
	}

	var resp PaginatedResponse[Alias]
	if err := s.client.get(ctx, "/aliases", q, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create creates a new alias.
func (s *AliasesService) Create(ctx context.Context, params *CreateAliasParams) (*Alias, error) {
	if params == nil {
		return nil, fmt.Errorf("cycletask: CreateAliasParams must not be nil")
	}
	var resp aliasWrapper
	if err := s.client.post(ctx, "/aliases", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Alias, nil
}

// Update modifies an existing alias by ID.
func (s *AliasesService) Update(ctx context.Context, id string, params *UpdateAliasParams) (*Alias, error) {
	if params == nil {
		return nil, fmt.Errorf("cycletask: UpdateAliasParams must not be nil")
	}
	var resp aliasWrapper
	if err := s.client.put(ctx, fmt.Sprintf("/aliases/%s", id), params, &resp); err != nil {
		return nil, err
	}
	return &resp.Alias, nil
}

// Delete removes an alias by ID.
func (s *AliasesService) Delete(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/aliases/%s", id), nil)
}

// GetLogs retrieves forwarding logs for a specific alias. Pass nil for params to use defaults.
func (s *AliasesService) GetLogs(ctx context.Context, id string, params *ListLogsParams) (*PaginatedResponse[ForwardLog], error) {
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
	if err := s.client.get(ctx, fmt.Sprintf("/aliases/%s/logs", id), q, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
