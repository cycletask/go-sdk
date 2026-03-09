package cycletask

// Domain represents a mail forwarding domain.
type Domain struct {
	ID                  string `json:"_id"`
	Domain              string `json:"domain"`
	IsVerified          bool   `json:"isVerified"`
	MXVerified          bool   `json:"mxVerified"`
	SPFVerified         bool   `json:"spfVerified"`
	DKIMVerified        bool   `json:"dkimVerified"`
	DMARCVerified       bool   `json:"dmarcVerified"`
	CatchAll            bool   `json:"catchAll"`
	CatchAllDestination string `json:"catchAllDestination,omitempty"`
	AliasCount          int    `json:"aliasCount,omitempty"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
}

// Alias represents a mail forwarding alias.
type Alias struct {
	ID              string   `json:"_id"`
	Alias           string   `json:"alias"`
	FullAddress     string   `json:"fullAddress"`
	DomainID        string   `json:"domainId"`
	Destinations    []string `json:"destinations"`
	IsActive        bool     `json:"isActive"`
	EmailsForwarded int      `json:"emailsForwarded"`
	LastForwardedAt string   `json:"lastForwardedAt,omitempty"`
	Description     string   `json:"description,omitempty"`
	PrivacyMode     bool     `json:"privacyMode"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

// DNSRecord represents a DNS record required for domain verification.
type DNSRecord struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Priority *int   `json:"priority,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
	Status   string `json:"status,omitempty"`
}

// ForwardLog represents a single mail forwarding log entry.
type ForwardLog struct {
	ID          string `json:"_id"`
	AliasID     string `json:"aliasId,omitempty"`
	From        string `json:"from"`
	To          string `json:"to"`
	Subject     string `json:"subject"`
	Status      string `json:"status"`
	Error       string `json:"error,omitempty"`
	ProcessedAt string `json:"processedAt,omitempty"`
	CreatedAt   string `json:"createdAt"`
}

// Pagination holds pagination metadata.
type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
	Pages int `json:"pages"`
}

// PaginatedResponse wraps a paginated list of items.
type PaginatedResponse[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// StatsOverview holds aggregate forwarding statistics.
type StatsOverview struct {
	TotalForwarded int `json:"totalForwarded"`
	TotalFailed    int `json:"totalFailed"`
	TotalAliases   int `json:"totalAliases"`
	TotalDomains   int `json:"totalDomains"`
	ActiveAliases  int `json:"activeAliases"`
}

// ChartDataPoint represents a single data point in a chart time series.
type ChartDataPoint struct {
	Date      string `json:"date"`
	Forwarded int    `json:"forwarded"`
	Failed    int    `json:"failed"`
}

// StatusInfo represents the overall service status.
type StatusInfo struct {
	Status   string          `json:"status"`
	Version  string          `json:"version,omitempty"`
	Uptime   string          `json:"uptime,omitempty"`
	Services []ServiceStatus `json:"services,omitempty"`
}

// ServiceStatus represents the status of an individual service component.
type ServiceStatus struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// UptimeInfo represents service uptime statistics.
type UptimeInfo struct {
	Uptime     float64       `json:"uptime"`
	UptimeDays int           `json:"uptimeDays"`
	LastDownAt string        `json:"lastDownAt,omitempty"`
	History    []UptimeEntry `json:"history,omitempty"`
}

// UptimeEntry represents a single uptime history entry.
type UptimeEntry struct {
	Date   string  `json:"date"`
	Uptime float64 `json:"uptime"`
}

// Incident represents a service incident.
type Incident struct {
	ID         string `json:"_id"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	CreatedAt  string `json:"createdAt"`
	ResolvedAt string `json:"resolvedAt,omitempty"`
}

// --- Request parameter types ---

// CreateDomainParams holds parameters for creating a new domain.
type CreateDomainParams struct {
	Domain string `json:"domain"`
}

// ListAliasesParams holds query parameters for listing aliases.
type ListAliasesParams struct {
	Page   int    `json:"page,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Search string `json:"search,omitempty"`
	Domain string `json:"domain,omitempty"`
	Status string `json:"status,omitempty"`
	Sort   string `json:"sort,omitempty"`
}

// CreateAliasParams holds parameters for creating a new alias.
type CreateAliasParams struct {
	Alias        string   `json:"alias"`
	DomainID     string   `json:"domainId"`
	Destinations []string `json:"destinations"`
	Description  string   `json:"description,omitempty"`
	PrivacyMode  *bool    `json:"privacyMode,omitempty"`
}

// UpdateAliasParams holds parameters for updating an alias.
// Use pointer fields so callers can distinguish between "not set" and "set to zero value".
type UpdateAliasParams struct {
	Alias        *string   `json:"alias,omitempty"`
	Destinations *[]string `json:"destinations,omitempty"`
	IsActive     *bool     `json:"isActive,omitempty"`
	Description  *string   `json:"description,omitempty"`
	PrivacyMode  *bool     `json:"privacyMode,omitempty"`
}

// ListLogsParams holds query parameters for listing forwarding logs.
type ListLogsParams struct {
	Page   int    `json:"page,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Status string `json:"status,omitempty"`
	Search string `json:"search,omitempty"`
}

// ChartParams holds query parameters for the stats chart endpoint.
type ChartParams struct {
	Days int `json:"days,omitempty"`
}

// --- Convenience helpers for pointer fields ---

// Bool returns a pointer to a bool value.
func Bool(v bool) *bool { return &v }

// String returns a pointer to a string value.
func String(v string) *string { return &v }

// Int returns a pointer to an int value.
func Int(v int) *int { return &v }

// Strings returns a pointer to a string slice.
func Strings(v []string) *[]string { return &v }
