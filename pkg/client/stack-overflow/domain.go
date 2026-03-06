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

type Question struct {
	QuestionID   int      `json:"question_id"`
	Title        string   `json:"title"`
	Score        int      `json:"score"`
	ViewCount    int      `json:"view_count"`
	AnswerCount  int      `json:"answer_count"`
	IsAnswered   bool     `json:"is_answered"`
	Tags         []string `json:"tags"`
	CreationDate int64    `json:"creation_date"`
	LastActivity int64    `json:"last_activity_date"`
	Link         string   `json:"link"`
	Owner        Owner    `json:"owner"`
}

type Owner struct {
	UserID      int    `json:"user_id"`
	DisplayName string `json:"display_name"`
	Reputation  int    `json:"reputation"`
	Link        string `json:"link"`
}
