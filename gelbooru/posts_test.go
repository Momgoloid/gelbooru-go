package gelbooru

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPostsBuildURLIncludesDocumentedParameters(t *testing.T) {
	client := NewClient("user", "key")

	rawURL, err := client.Posts().
		Limit(1000).
		ChangeID(1780769759).
		Deleted().
		LastID(42).
		buildURL()
	if err != nil {
		t.Fatalf("buildURL returned error: %v", err)
	}

	values := queryValues(t, rawURL)
	assertQueryValue(t, values, "s", "post")
	assertQueryValue(t, values, "limit", "1000")
	assertQueryValue(t, values, "cid", "1780769759")
	assertQueryValue(t, values, "deleted", "show")
	assertQueryValue(t, values, "last_id", "42")
	assertQueryValue(t, values, "json", "1")
	assertQueryValue(t, values, "user_id", "user")
	assertQueryValue(t, values, "api_key", "key")
}

func TestPostsLimitRejectsValuesAboveGelbooruCap(t *testing.T) {
	_, err := NewClient("", "").Posts().Limit(1001).Find()
	if err == nil {
		t.Fatal("expected error for limit above 1000")
	}

	if !errors.Is(err, ErrLimitTooHigh) {
		t.Fatalf("expected ErrLimitTooHigh, got %v", err)
	}
}

func TestPostsRandomSortBuildsDocumentedTags(t *testing.T) {
	tests := []struct {
		name  string
		build func(*PostsRequestBuilder) *PostsRequestBuilder
		want  string
	}{
		{
			name: "random",
			build: func(b *PostsRequestBuilder) *PostsRequestBuilder {
				return b.SortRandom()
			},
			want: "sort:random",
		},
		{
			name: "seeded random",
			build: func(b *PostsRequestBuilder) *PostsRequestBuilder {
				return b.SortRandomSeed(3456)
			},
			want: "sort:random:3456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rawURL, err := tt.build(NewClient("", "").Posts()).buildURL()
			if err != nil {
				t.Fatalf("buildURL returned error: %v", err)
			}

			values := queryValues(t, rawURL)
			assertTagsContain(t, values, tt.want)
		})
	}
}

func TestPostsRandomSortRejectsInvalidSeed(t *testing.T) {
	_, err := NewClient("", "").Posts().SortRandomSeed(10001).Find()
	if err == nil {
		t.Fatal("expected error for random seed above 10000")
	}

	if !errors.Is(err, ErrRandomSeedOutOfRange) {
		t.Fatalf("expected ErrRandomSeedOutOfRange, got %v", err)
	}
}

func TestUnmarshalPostsParsesDocumentedJSON(t *testing.T) {
	body := []byte(`{
		"@attributes": {"limit": 1, "offset": 0, "count": 1},
		"post": [{
			"id": 14234244,
			"rating": "general",
			"tags": "1girl absurdres arknights",
			"file_url": "https://img2.gelbooru.com/images/example.png"
		}]
	}`)

	posts, err := unmarshalPosts(body)
	if err != nil {
		t.Fatalf("unmarshalPosts returned error: %v", err)
	}

	if posts.Attributes.Count != 1 {
		t.Fatalf("expected count 1, got %d", posts.Attributes.Count)
	}

	if got := posts.Posts[0].Rating; got != "general" {
		t.Fatalf("expected rating general, got %q", got)
	}
}

func TestPostsFindFetchesAndParsesPosts(t *testing.T) {
	client, requests := newTestClient(t, http.StatusOK, `{
		"@attributes": {"limit": 1, "offset": 0, "count": 1},
		"post": [{"id": 1, "rating": "general", "file_url": "https://example.com/1.png"}]
	}`)

	posts, err := client.Posts().
		PostID(1).
		PageNumber(2).
		Tags("1girl", "green_eyes").
		BlackList("skirt").
		FilterAI().
		Rating(General).
		ParentPostID(10).
		Where(FilterByScore, GreaterEqual, 5).
		SortBy(SortByScore).
		Asc().
		Find()
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}

	if len(posts.Posts) != 1 {
		t.Fatalf("expected one post, got %d", len(posts.Posts))
	}

	values := (*requests)[0].URL.Query()
	assertQueryValue(t, values, "id", "1")
	assertQueryValue(t, values, "pid", "2")
	assertTagsContain(t, values, "1girl")
	assertTagsContain(t, values, "-skirt")
	assertTagsContain(t, values, "-ai_generated")
	assertTagsContain(t, values, "rating:general")
	assertTagsContain(t, values, "parent:10")
	assertTagsContain(t, values, "score:>=5")
	assertTagsContain(t, values, "sort:score:asc")
}

func TestPostsFindReturnsRequestErrors(t *testing.T) {
	client, _ := newTestClient(t, http.StatusInternalServerError, `server error`)

	_, err := client.Posts().Find()
	if err == nil {
		t.Fatal("expected request error")
	}
}

func TestPostsValidationErrors(t *testing.T) {
	tests := []struct {
		name  string
		build func(*PostsRequestBuilder) *PostsRequestBuilder
		want  error
	}{
		{"post id", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.PostID(0) }, ErrNonPositivePostID},
		{"limit", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.Limit(0) }, ErrNonPositiveLimit},
		{"page", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.PageNumber(0) }, ErrNonPositivePageNumber},
		{"change id", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.ChangeID(0) }, ErrNonPositiveChangeID},
		{"last id", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.LastID(0) }, ErrNonPositiveLastID},
		{"rating", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.Rating(Rating("bad")) }, ErrUnknownRating},
		{"parent", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.ParentPostID(0) }, ErrNonPositiveParentPostID},
		{"filter type", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.Where(FilterType("bad"), Equal, 1) }, ErrUnknownFilteringType},
		{"operator", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.Where(FilterByScore, Operator("bad"), 1) }, ErrUnknownOperation},
		{"sort type", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.SortBy(SortableType("bad")) }, ErrUnknownSortingType},
		{"sort order without sort by", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.Asc() }, ErrSortByWasNotCalled},
		{"two sort orders", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.SortBy(SortByID).Asc().Desc() }, ErrTwoSortingOrders},
		{"two sort modes", func(b *PostsRequestBuilder) *PostsRequestBuilder { return b.SortRandom().SortBy(SortByID) }, ErrSortByWasCalledTwiceOrMore},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.build(NewClient("", "").Posts()).Find()
			if err == nil {
				t.Fatal("expected validation error")
			}

			if !errors.Is(err, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, err)
			}
		})
	}
}

func TestUnmarshalPostsRejectsMalformedJSON(t *testing.T) {
	_, err := unmarshalPosts([]byte(`{`))
	if err == nil {
		t.Fatal("expected malformed JSON error")
	}
}

func TestTagsSliceSplitsFields(t *testing.T) {
	var tags TagsSlice
	if err := tags.UnmarshalJSON([]byte(`"  one   two  "`)); err != nil {
		t.Fatalf("UnmarshalJSON returned error: %v", err)
	}

	if got := strings.Join(tags, ","); got != "one,two" {
		t.Fatalf("expected compact fields, got %q", got)
	}
}

func queryValues(t *testing.T, rawURL string) url.Values {
	t.Helper()

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}

	return parsedURL.Query()
}

func newTestClient(t *testing.T, status int, body string) (*Client, *[]*http.Request) {
	t.Helper()

	requests := make([]*http.Request, 0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client := NewClient("user", "key")
	client.baseURL = server.URL + "/index.php?page=dapi&q=index"
	client.httpClient = server.Client()

	return client, &requests
}

func assertQueryValue(t *testing.T, values url.Values, key string, want string) {
	t.Helper()

	if got := values.Get(key); got != want {
		t.Fatalf("expected query %s=%q, got %q in %q", key, want, got, values.Encode())
	}
}

func assertTagsContain(t *testing.T, values url.Values, want string) {
	t.Helper()

	if got := values.Get("tags"); !strings.Contains(got, want) {
		t.Fatalf("expected tags to contain %q, got %q", want, got)
	}
}
