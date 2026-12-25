package request

import (
	"encoding/json"
	"testing"
	"time"
)

func TestOptional_UnmarshalJSON(t *testing.T) {
	type payload struct {
		Title     Optional[string]    `json:"title"`
		ExpiresAt Optional[time.Time] `json:"expires_at"`
		TagIDs    Optional[[]string]  `json:"tag_ids"`
	}

	t.Run("omitted fields have Set=false", func(t *testing.T) {
		var p payload
		if err := json.Unmarshal([]byte(`{}`), &p); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if p.Title.Set || p.ExpiresAt.Set || p.TagIDs.Set {
			t.Fatalf("expected all Set=false, got %+v", p)
		}
	})

	t.Run("explicit null has Set=true and Value=nil", func(t *testing.T) {
		var p payload
		if err := json.Unmarshal([]byte(`{"title":null,"expires_at":null,"tag_ids":null}`), &p); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if !p.Title.Set || p.Title.Value != nil {
			t.Fatalf("expected Title Set=true Value=nil, got %+v", p.Title)
		}
		if !p.ExpiresAt.Set || p.ExpiresAt.Value != nil {
			t.Fatalf("expected ExpiresAt Set=true Value=nil, got %+v", p.ExpiresAt)
		}
		if !p.TagIDs.Set || p.TagIDs.Value != nil {
			t.Fatalf("expected TagIDs Set=true Value=nil, got %+v", p.TagIDs)
		}
	})

	t.Run("present values decode properly", func(t *testing.T) {
		var p payload
		raw := `{"title":"Launch","expires_at":"2027-01-01T00:00:00Z","tag_ids":["a","b"]}`
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if !p.Title.Set || p.Title.Value == nil || *p.Title.Value != "Launch" {
			t.Fatalf("unexpected Title: %+v", p.Title)
		}
		if !p.ExpiresAt.Set || p.ExpiresAt.Value == nil || p.ExpiresAt.Value.Year() != 2027 {
			t.Fatalf("unexpected ExpiresAt: %+v", p.ExpiresAt)
		}
		if !p.TagIDs.Set || p.TagIDs.Value == nil || len(*p.TagIDs.Value) != 2 {
			t.Fatalf("unexpected TagIDs: %+v", p.TagIDs)
		}
	})
}
