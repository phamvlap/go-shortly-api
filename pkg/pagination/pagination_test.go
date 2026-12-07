package pagination

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestPageNumberParams_SanitizeOffsetLimit(t *testing.T) {
	tests := []struct {
		name       string
		in         PageNumberParams
		wantPage   int
		wantSize   int
		wantOffset int
		wantLimit  int
	}{
		{name: "zero values", in: PageNumberParams{Page: 0, PageSize: 0}, wantPage: 1, wantSize: 10, wantOffset: 0, wantLimit: 10},
		{name: "negative values", in: PageNumberParams{Page: -5, PageSize: -2}, wantPage: 1, wantSize: 10, wantOffset: 0, wantLimit: 10},
		{name: "min boundary", in: PageNumberParams{Page: 1, PageSize: 1}, wantPage: 1, wantSize: 1, wantOffset: 0, wantLimit: 1},
		{name: "max boundary", in: PageNumberParams{Page: 3, PageSize: 100}, wantPage: 3, wantSize: 100, wantOffset: 200, wantLimit: 100},
		{name: "exceeds max page size", in: PageNumberParams{Page: 2, PageSize: 101}, wantPage: 2, wantSize: 100, wantOffset: 100, wantLimit: 100},
		{name: "normal values", in: PageNumberParams{Page: 4, PageSize: 25}, wantPage: 4, wantSize: 25, wantOffset: 75, wantLimit: 25},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.in
			p.Sanitize()
			if p.Page != tc.wantPage || p.PageSize != tc.wantSize {
				t.Fatalf("Sanitize() => page=%d size=%d, want %d/%d", p.Page, p.PageSize, tc.wantPage, tc.wantSize)
			}
			if p.Offset() != tc.wantOffset {
				t.Fatalf("Offset() = %d, want %d", p.Offset(), tc.wantOffset)
			}
			if p.Limit() != tc.wantLimit {
				t.Fatalf("Limit() = %d, want %d", p.Limit(), tc.wantLimit)
			}
		})
	}
}

func TestBuildPageNumberResponse(t *testing.T) {
	t.Run("nil items becomes empty JSON array", func(t *testing.T) {
		resp := BuildPageNumberResponse[string](nil, 0, PageNumberParams{Page: 1, PageSize: 10}, "/api/v1/urls")
		if resp.Items == nil || len(resp.Items) != 0 {
			t.Fatalf("expected non-nil empty slice, got %#v", resp.Items)
		}
		raw, err := json.Marshal(resp)
		if err != nil {
			t.Fatalf("marshal error: %v", err)
		}
		if !strings.Contains(string(raw), `"items":[]`) {
			t.Fatalf("expected items:[], got %s", string(raw))
		}
		if resp.Meta.TotalPages != 0 || resp.Links.Prev != nil || resp.Links.Next != nil {
			t.Fatalf("unexpected meta/links for 0 items: %+v", resp)
		}
	})

	t.Run("middle page preserves query params and builds relative links", func(t *testing.T) {
		resp := BuildPageNumberResponse([]int{1, 2}, 21, PageNumberParams{Page: 2, PageSize: 10}, "https://short.ly/api/v1/urls?status=active&page=2&page_size=10")
		if resp.Meta.TotalPages != 3 {
			t.Fatalf("expected 3 total pages, got %d", resp.Meta.TotalPages)
		}
		if resp.Links.Prev == nil || resp.Links.Next == nil {
			t.Fatalf("expected both prev and next links, got %+v", resp.Links)
		}

		prevU, err := url.Parse(*resp.Links.Prev)
		if err != nil {
			t.Fatalf("invalid prev URL: %v", err)
		}
		if prevU.Path != "/api/v1/urls" || prevU.Query().Get("page") != "1" || prevU.Query().Get("page_size") != "10" || prevU.Query().Get("status") != "active" {
			t.Fatalf("unexpected prev link: %q", *resp.Links.Prev)
		}

		nextU, err := url.Parse(*resp.Links.Next)
		if err != nil {
			t.Fatalf("invalid next URL: %v", err)
		}
		if nextU.Path != "/api/v1/urls" || nextU.Query().Get("page") != "3" || nextU.Query().Get("page_size") != "10" || nextU.Query().Get("status") != "active" {
			t.Fatalf("unexpected next link: %q", *resp.Links.Next)
		}
	})

	t.Run("first and last page boundaries", func(t *testing.T) {
		first := BuildPageNumberResponse([]int{1}, 20, PageNumberParams{Page: 1, PageSize: 10}, "/urls")
		if first.Meta.TotalPages != 2 || first.Links.Prev != nil || first.Links.Next == nil {
			t.Fatalf("unexpected first page: %+v", first)
		}

		last := BuildPageNumberResponse([]int{1}, 20, PageNumberParams{Page: 2, PageSize: 10}, "/urls")
		if last.Links.Prev == nil || last.Links.Next != nil {
			t.Fatalf("unexpected last page: %+v", last)
		}

		onePast := BuildPageNumberResponse([]int{}, 20, PageNumberParams{Page: 3, PageSize: 10}, "/urls")
		if onePast.Links.Prev == nil || onePast.Links.Next != nil {
			t.Fatalf("expected prev link on totalPages+1, got %+v", onePast.Links)
		}

		farPast := BuildPageNumberResponse([]int{}, 20, PageNumberParams{Page: 4, PageSize: 10}, "/urls")
		if farPast.Links.Prev != nil || farPast.Links.Next != nil {
			t.Fatalf("expected nil links beyond totalPages+1, got %+v", farPast.Links)
		}
	})

	t.Run("invalid raw URL produces nil links without panic", func(t *testing.T) {
		resp := BuildPageNumberResponse([]int{1}, 30, PageNumberParams{Page: 2, PageSize: 10}, "://bad-url")
		if resp.Links.Prev != nil || resp.Links.Next != nil {
			t.Fatalf("expected nil links for invalid URL, got %+v", resp.Links)
		}
	})
}
