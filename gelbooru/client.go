// Package gelbooru provides a client for interacting with the gelbooru.com API.
package gelbooru

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client represents a client for the gelbooru.com API.
// It holds user credentials and an HTTP client to perform requests.
type Client struct {
	UserID     string
	APIKey     string
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new instance of the gelbooru client.
// It requires a user ID and an API key for authentication.
func NewClient(id string, apiKey string) *Client {
	return &Client{
		UserID:  id,
		APIKey:  apiKey,
		baseURL: "https://gelbooru.com/index.php?page=dapi&q=index",
		httpClient: &http.Client{
			Timeout: time.Second * 5,
		},
	}
}

// Posts returns a PostsRequestBuilder for building a request to fetch posts.
// This builder allows for chaining methods to specify query parameters like tags, limits, etc.
func (c *Client) Posts() *PostsRequestBuilder {
	return &PostsRequestBuilder{
		options: PostsOptions{},
		client:  c,
	}
}

// Comments returns a CommentsRequestBuilder for building a request to fetch comments.
func (c *Client) Comments() *CommentsRequestBuilder {
	return &CommentsRequestBuilder{
		options: CommentsOptions{},
		client:  c,
	}
}

// Tags returns a TagsRequestBuilder for building a request to fetch tags.
func (c *Client) Tags() *TagsRequestBuilder {
	return &TagsRequestBuilder{
		options: TagsOptions{},
		client:  c,
	}
}

// doRequest performs an HTTP GET request to the specified URL. It returns an
// error for non-200 status codes, network issues, or problems reading the response body.
func (c *Client) doRequest(url string) ([]byte, error) {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("can't do request: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("can't read body: %v", err)
	}

	return body, nil
}
