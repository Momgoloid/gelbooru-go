package gelbooru

import (
	"errors"
	"net/http"
	"testing"
)

func TestCommentsBuildURLIncludesPostID(t *testing.T) {
	client := NewClient("user", "key")

	rawURL, err := client.Comments().PostID(123).buildURL()
	if err != nil {
		t.Fatalf("buildURL returned error: %v", err)
	}

	values := queryValues(t, rawURL)
	assertQueryValue(t, values, "s", "comment")
	assertQueryValue(t, values, "post_id", "123")
	assertQueryValue(t, values, "user_id", "user")
	assertQueryValue(t, values, "api_key", "key")
}

func TestCommentsPostIDRejectsNonPositiveValues(t *testing.T) {
	_, err := NewClient("", "").Comments().PostID(0).Find()
	if err == nil {
		t.Fatal("expected error for zero post id")
	}
}

func TestUnmarshalCommentsParsesDocumentedXML(t *testing.T) {
	body := []byte(`<comments type="array"><comment created_at="Sat Jun 06 13:15:58 -0500 2026" post_id="123" body="hello" creator="alice" id="7" creator_id="9"></comment></comments>`)

	comments, err := unmarshalComments(body)
	if err != nil {
		t.Fatalf("unmarshalComments returned error: %v", err)
	}

	if len(comments.Comment) != 1 {
		t.Fatalf("expected one comment, got %d", len(comments.Comment))
	}

	if got := comments.Comment[0].Body; got != "hello" {
		t.Fatalf("expected body hello, got %q", got)
	}

	if got := comments.Comment[0].PostID; got != 123 {
		t.Fatalf("expected post id 123, got %d", got)
	}
}

func TestCommentsFindFetchesAndParsesComments(t *testing.T) {
	client, requests := newTestClient(t, http.StatusOK, `<comments type="array"><comment created_at="Sat Jun 06 13:15:58 -0500 2026" post_id="123" body="hello" creator="alice" id="7" creator_id="9"></comment></comments>`)

	comments, err := client.Comments().PostID(123).Find()
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}

	if len(comments.Comment) != 1 {
		t.Fatalf("expected one comment, got %d", len(comments.Comment))
	}

	values := (*requests)[0].URL.Query()
	assertQueryValue(t, values, "s", "comment")
	assertQueryValue(t, values, "post_id", "123")
}

func TestCommentsPostIDWrapsValidationError(t *testing.T) {
	_, err := NewClient("", "").Comments().PostID(0).Find()
	if !errors.Is(err, ErrNonPositiveCommentPostID) {
		t.Fatalf("expected ErrNonPositiveCommentPostID, got %v", err)
	}
}

func TestUnmarshalCommentsRejectsMalformedXML(t *testing.T) {
	_, err := unmarshalComments([]byte(`<comments>`))
	if err == nil {
		t.Fatal("expected malformed XML error")
	}
}
