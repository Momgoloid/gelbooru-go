package gelbooru

import (
	"errors"
	"net/http"
	"testing"
)

func TestTagsBuildURLIncludesDocumentedParameters(t *testing.T) {
	client := NewClient("user", "key")

	rawURL, err := client.Tags().
		ID(136).
		Limit(25).
		AfterID(100).
		Name("translation_request").
		Names("schoolgirl", "moon", "cat").
		NamePattern("%cat%").
		OrderBy(TagOrderByCount).
		Order(Descending).
		buildURL()
	if err != nil {
		t.Fatalf("buildURL returned error: %v", err)
	}

	values := queryValues(t, rawURL)
	assertQueryValue(t, values, "s", "tag")
	assertQueryValue(t, values, "id", "136")
	assertQueryValue(t, values, "limit", "25")
	assertQueryValue(t, values, "after_id", "100")
	assertQueryValue(t, values, "name", "translation_request")
	assertQueryValue(t, values, "names", "schoolgirl moon cat")
	assertQueryValue(t, values, "name_pattern", "%cat%")
	assertQueryValue(t, values, "orderby", "count")
	assertQueryValue(t, values, "order", "DESC")
	assertQueryValue(t, values, "json", "1")
	assertQueryValue(t, values, "user_id", "user")
	assertQueryValue(t, values, "api_key", "key")
}

func TestTagsRejectsInvalidOrderBy(t *testing.T) {
	_, err := NewClient("", "").Tags().OrderBy(TagOrderBy("invalid")).Find()
	if err == nil {
		t.Fatal("expected error for invalid order by")
	}
}

func TestUnmarshalTagsParsesDocumentedJSON(t *testing.T) {
	body := []byte(`{
		"@attributes": {"limit": 1, "offset": 0, "count": 1},
		"tag": [{
			"id": 136,
			"name": "translation_request",
			"count": 852212,
			"type": 5,
			"ambiguous": 0
		}]
	}`)

	tags, err := unmarshalTags(body)
	if err != nil {
		t.Fatalf("unmarshalTags returned error: %v", err)
	}

	if tags.Attributes.Count != 1 {
		t.Fatalf("expected count 1, got %d", tags.Attributes.Count)
	}

	if got := tags.Tag[0].Name; got != "translation_request" {
		t.Fatalf("expected tag name translation_request, got %q", got)
	}
}

func TestTagsFindFetchesAndParsesTags(t *testing.T) {
	client, requests := newTestClient(t, http.StatusOK, `{
		"@attributes": {"limit": 1, "offset": 0, "count": 1},
		"tag": [{"id": 136, "name": "translation_request", "count": 852212, "type": 5, "ambiguous": 0}]
	}`)

	tags, err := client.Tags().
		ID(136).
		Limit(1).
		AfterID(100).
		Name("translation_request").
		Names("schoolgirl", "moon").
		NamePattern("%cat%").
		OrderBy(TagOrderByName).
		Order(Ascending).
		Find()
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}

	if len(tags.Tag) != 1 {
		t.Fatalf("expected one tag, got %d", len(tags.Tag))
	}

	values := (*requests)[0].URL.Query()
	assertQueryValue(t, values, "s", "tag")
	assertQueryValue(t, values, "id", "136")
	assertQueryValue(t, values, "limit", "1")
	assertQueryValue(t, values, "after_id", "100")
	assertQueryValue(t, values, "name", "translation_request")
	assertQueryValue(t, values, "names", "schoolgirl moon")
	assertQueryValue(t, values, "name_pattern", "%cat%")
	assertQueryValue(t, values, "orderby", "name")
	assertQueryValue(t, values, "order", "ASC")
}

func TestTagsValidationErrors(t *testing.T) {
	tests := []struct {
		name  string
		build func(*TagsRequestBuilder) *TagsRequestBuilder
		want  error
	}{
		{"id", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.ID(0) }, ErrNonPositiveTagID},
		{"limit low", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.Limit(0) }, ErrNonPositiveLimit},
		{"limit high", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.Limit(MaxLimit + 1) }, ErrLimitTooHigh},
		{"after id", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.AfterID(0) }, ErrNonPositiveAfterID},
		{"name", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.Name("") }, ErrEmptyTagName},
		{"names", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.Names("ok", "") }, ErrEmptyTagName},
		{"pattern", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.NamePattern("") }, ErrEmptyTagNamePattern},
		{"order", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.Order(TagOrder("bad")) }, ErrUnknownTagOrder},
		{"orderby", func(b *TagsRequestBuilder) *TagsRequestBuilder { return b.OrderBy(TagOrderBy("bad")) }, ErrUnknownTagOrderBy},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.build(NewClient("", "").Tags()).Find()
			if err == nil {
				t.Fatal("expected validation error")
			}

			if !errors.Is(err, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, err)
			}
		})
	}
}

func TestUnmarshalTagsRejectsMalformedJSON(t *testing.T) {
	_, err := unmarshalTags([]byte(`{`))
	if err == nil {
		t.Fatal("expected malformed JSON error")
	}
}
