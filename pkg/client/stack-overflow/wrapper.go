package stackoverflow

type Wrapper[T ~[]V, V any] struct {
	Items          T    `json:"items"`
	HasMore        bool `json:"has_more"`
	QuotaMax       int  `json:"quota_max"`
	QuotaRemaining int  `json:"quota_remaining"`
	Page           int  `json:"page"`
	PageSize       int  `json:"page_size"`
	Total          int  `json:"total"`
}
