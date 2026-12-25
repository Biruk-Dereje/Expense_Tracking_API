package user

import (
	"net/url"
	"testing"
)

func TestParseListingUserRequestDefaultsAndFilters(t *testing.T) {
	defaults, err := parseListingUserRequest(url.Values{})
	if err != nil {
		t.Fatalf("parse defaults: %v", err)
	}
	if defaults.Page != 1 || defaults.Limit != 20 || defaults.Sort != "created_at" || defaults.Order != "desc" {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}

	request, err := parseListingUserRequest(url.Values{
		"page":   {"2"},
		"limit":  {"10"},
		"role":   {" ADMIN "},
		"search": {"  john  "},
		"sort":   {"EMAIL"},
		"order":  {"ASC"},
	})
	if err != nil {
		t.Fatalf("parse filters: %v", err)
	}
	if request.Page != 2 || request.Limit != 10 ||
		request.Role != "admin" || request.Search != "john" ||
		request.Sort != "email" || request.Order != "asc" {
		t.Fatalf("unexpected parsed request: %+v", request)
	}
}

func TestParseListingUserRequestRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		query url.Values
	}{
		{name: "invalid page", query: url.Values{"page": {"zero"}}},
		{name: "zero limit", query: url.Values{"limit": {"0"}}},
		{name: "limit too high", query: url.Values{"limit": {"101"}}},
		{name: "invalid role", query: url.Values{"role": {"owner"}}},
		{name: "unsupported sort", query: url.Values{"sort": {"id"}}},
		{name: "invalid order", query: url.Values{"order": {"sideways"}}},
		{name: "page offset overflow", query: url.Values{
			"page":  {"2147483647"},
			"limit": {"100"},
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseListingUserRequest(test.query); err == nil {
				t.Fatal("expected invalid query parameters to be rejected")
			}
		})
	}
}
