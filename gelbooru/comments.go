package gelbooru

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"strconv"
)

var ErrNonPositiveCommentPostID = errors.New("comment post id can't be less than or equal to zero")

// CommentsRequestBuilder is a builder for creating and executing API requests for comments.
type CommentsRequestBuilder struct {
	options CommentsOptions
	client  *Client
	errors  []error
}

// CommentsOptions holds all the configurable parameters for a comments API request.
type CommentsOptions struct {
	PostID int
}

// PostID restricts comments to a specific post.
func (b *CommentsRequestBuilder) PostID(postID int) *CommentsRequestBuilder {
	if postID <= 0 {
		b.errors = append(b.errors, ErrNonPositiveCommentPostID)
		return b
	}

	b.options.PostID = postID
	return b
}

// Find executes the request to the API and returns comments.
func (b *CommentsRequestBuilder) Find() (Comments, error) {
	if len(b.errors) != 0 {
		err := errors.Join(b.errors...)
		return Comments{}, fmt.Errorf("invalid arguments: %w", err)
	}

	url, err := b.buildURL()
	if err != nil {
		return Comments{}, fmt.Errorf("failed to build url: %v", err)
	}

	commentsBytes, err := b.client.doRequest(url)
	if err != nil {
		return Comments{}, fmt.Errorf("failed to do get comments request: %v", err)
	}

	comments, err := unmarshalComments(commentsBytes)
	if err != nil {
		return Comments{}, fmt.Errorf("failed to unmarshal comments: %v", err)
	}

	return comments, nil
}

func (b *CommentsRequestBuilder) buildURL() (string, error) {
	u, err := url.Parse(b.client.baseURL)
	if err != nil {
		return "", fmt.Errorf("can't parse base URL: %w", err)
	}

	q := u.Query()
	b.addOptions(&q)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

func (b *CommentsRequestBuilder) addOptions(q *url.Values) {
	q.Set("s", "comment")

	postID := strconv.Itoa(b.options.PostID)
	if postID != "0" {
		q.Set("post_id", postID)
	}

	q.Set("user_id", b.client.UserID)
	q.Set("api_key", b.client.APIKey)
}

func unmarshalComments(commentsBytes []byte) (Comments, error) {
	if len(commentsBytes) == 0 {
		return Comments{}, nil
	}

	var comments Comments

	err := xml.Unmarshal(commentsBytes, &comments)
	if err != nil {
		return Comments{}, fmt.Errorf("failed to unmarshal comments: %v", err)
	}

	return comments, nil
}
