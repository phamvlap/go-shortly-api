package pagination

import (
	"fmt"
	"math"
	"net/url"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 10
	MaxPageSize     = 100
)

type PageNumberParams struct {
	Page     int `json:"page" query:"page"`
	PageSize int `json:"page_size" query:"page_size"`
}

func (p *PageNumberParams) Sanitize() {
	if p.Page < 1 {
		p.Page = DefaultPage
	}

	if p.PageSize < 1 {
		p.PageSize = DefaultPageSize
	} else if p.PageSize > MaxPageSize {
		p.PageSize = MaxPageSize
	}
}

func (p PageNumberParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func (p PageNumberParams) Limit() int {
	return p.PageSize
}

type PageNumberLinks struct {
	Prev *string `json:"prev"`
	Next *string `json:"next"`
}

type PageNumberMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

type PageNumberResponse[T any] struct {
	Items []T             `json:"items"`
	Meta  PageNumberMeta  `json:"meta"`
	Links PageNumberLinks `json:"links"`
}

func buildPageURL(parsedURL *url.URL, page int, pageSize int, condition bool) *string {
	if !condition || parsedURL == nil {
		return nil
	}

	// Copy existing query parameters
	queryParams := parsedURL.Query()
	queryParams.Set("page", fmt.Sprintf("%d", page))
	queryParams.Set("page_size", fmt.Sprintf("%d", pageSize))

	// Build the relative URL with updated query parameters
	relativeURL := fmt.Sprintf("%s?%s", parsedURL.Path, queryParams.Encode())
	return &relativeURL
}

func BuildPageNumberResponse[T any](items []T, totalItems int64, params PageNumberParams, rawURL string) PageNumberResponse[T] {
	// Ensure items is not nil to avoid null in JSON response
	if items == nil {
		items = make([]T, 0)
	}

	// Calculate total pages based on total items and page size
	totalPages := int(math.Ceil(float64(totalItems) / float64(params.PageSize)))

	// Parse the original URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		parsedURL = nil
	}

	return PageNumberResponse[T]{
		Items: items,
		Meta: PageNumberMeta{
			Page:       params.Page,
			PageSize:   params.PageSize,
			TotalItems: totalItems,
			TotalPages: totalPages,
		},
		Links: PageNumberLinks{
			Prev: buildPageURL(parsedURL, params.Page-1, params.PageSize, params.Page > 1 && params.Page <= totalPages+1),
			Next: buildPageURL(parsedURL, params.Page+1, params.PageSize, params.Page < totalPages),
		},
	}
}
