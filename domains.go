package cycletask

import (
	"context"
	"fmt"
)

// DomainsService handles communication with the domain-related endpoints of the
// CycleTask API.
type DomainsService struct {
	client *httpClient
}

// domainWrapper is used to unwrap single-object API responses.
type domainWrapper struct {
	Domain Domain `json:"domain"`
}

// domainsWrapper is used to unwrap list API responses.
type domainsWrapper struct {
	Domains []Domain `json:"domains"`
}

// dnsRecordsWrapper is used to unwrap the DNS records response.
type dnsRecordsWrapper struct {
	Records []DNSRecord `json:"records"`
}

// verifyWrapper is used to unwrap the verify response.
type verifyWrapper struct {
	Domain Domain `json:"domain"`
}

// List retrieves all domains for the authenticated account.
func (s *DomainsService) List(ctx context.Context) ([]Domain, error) {
	var resp domainsWrapper
	if err := s.client.get(ctx, "/domains", nil, &resp, true); err != nil {
		return nil, err
	}
	return resp.Domains, nil
}

// Get retrieves a single domain by ID.
func (s *DomainsService) Get(ctx context.Context, id string) (*Domain, error) {
	var resp domainWrapper
	if err := s.client.get(ctx, fmt.Sprintf("/domains/%s", id), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp.Domain, nil
}

// Create registers a new domain.
func (s *DomainsService) Create(ctx context.Context, params *CreateDomainParams) (*Domain, error) {
	if params == nil {
		return nil, fmt.Errorf("cycletask: CreateDomainParams must not be nil")
	}
	var resp domainWrapper
	if err := s.client.post(ctx, "/domains", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Domain, nil
}

// Delete removes a domain by ID.
func (s *DomainsService) Delete(ctx context.Context, id string) error {
	return s.client.del(ctx, fmt.Sprintf("/domains/%s", id), nil)
}

// Verify triggers domain verification for the given domain ID.
func (s *DomainsService) Verify(ctx context.Context, id string) (*Domain, error) {
	var resp verifyWrapper
	if err := s.client.post(ctx, fmt.Sprintf("/domains/%s/verify", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Domain, nil
}

// GetDNSRecords retrieves the required DNS records for the given domain ID.
func (s *DomainsService) GetDNSRecords(ctx context.Context, id string) ([]DNSRecord, error) {
	var resp dnsRecordsWrapper
	if err := s.client.get(ctx, fmt.Sprintf("/domains/%s/dns-records", id), nil, &resp, true); err != nil {
		return nil, err
	}
	return resp.Records, nil
}
