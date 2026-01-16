package response

// BaseResponse is the standard API response structure
type BaseResponse struct {
	Data         interface{} `json:"data"`
	MessageEN    string      `json:"message_en"`
	MessageID    string      `json:"message_id"`
	ResponseCode string      `json:"response_code"`
	Status       bool        `json:"status"`
	TitleEN      string      `json:"title_en"`
	TitleID      string      `json:"title_id"`
}

// PaginationMeta contains pagination metadata
type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	TotalPages  int   `json:"total_pages"`
	TotalItems  int64 `json:"total_items"`
	PerPage     int   `json:"per_page"`
}

// PaginatedResponse is the response structure with pagination
type PaginatedResponse struct {
	Data         interface{}    `json:"data"`
	MessageEN    string         `json:"message_en"`
	MessageID    string         `json:"message_id"`
	ResponseCode string         `json:"response_code"`
	Status       bool           `json:"status"`
	TitleEN      string         `json:"title_en"`
	TitleID      string         `json:"title_id"`
	Meta         PaginationMeta `json:"meta"`
}
