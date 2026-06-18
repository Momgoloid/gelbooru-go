package gelbooru

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

var (
	ErrNonPositiveTagID    = errors.New("tag id can't be less than or equal to zero")
	ErrNonPositiveAfterID  = errors.New("after id can't be less than or equal to zero")
	ErrEmptyTagName        = errors.New("tag name can't be empty")
	ErrEmptyTagNamePattern = errors.New("tag name pattern can't be empty")
	ErrUnknownTagOrder     = errors.New("unknown tag order was given")
	ErrUnknownTagOrderBy   = errors.New("unknown tag order by was given")
)

// TagOrder represents tag list sort direction.
type TagOrder string

const (
	Ascending  TagOrder = "ASC"
	Descending TagOrder = "DESC"
)

// TagOrderBy represents a field accepted by Gelbooru's tag orderby parameter.
type TagOrderBy string

const (
	TagOrderByDate  TagOrderBy = "date"
	TagOrderByCount TagOrderBy = "count"
	TagOrderByName  TagOrderBy = "name"
)

// TagsRequestBuilder is a builder for creating and executing API requests for tags.
type TagsRequestBuilder struct {
	options TagsOptions
	client  *Client
	errors  []error
}

// TagsOptions holds all the configurable parameters for a tags API request.
type TagsOptions struct {
	ID          int
	Limit       int
	AfterID     int
	Name        string
	Names       []string
	NamePattern string
	Order       TagOrder
	OrderBy     TagOrderBy
}

// ID fetches a specific tag by ID.
func (b *TagsRequestBuilder) ID(id int) *TagsRequestBuilder {
	if id <= 0 {
		b.errors = append(b.errors, ErrNonPositiveTagID)
		return b
	}

	b.options.ID = id
	return b
}

// Limit sets the maximum number of tags to retrieve.
func (b *TagsRequestBuilder) Limit(limit int) *TagsRequestBuilder {
	if limit <= 0 {
		b.errors = append(b.errors, ErrNonPositiveLimit)
		return b
	}

	if limit > MaxLimit {
		b.errors = append(b.errors, ErrLimitTooHigh)
		return b
	}

	b.options.Limit = limit
	return b
}

// AfterID returns tags with an ID greater than the provided ID.
func (b *TagsRequestBuilder) AfterID(afterID int) *TagsRequestBuilder {
	if afterID <= 0 {
		b.errors = append(b.errors, ErrNonPositiveAfterID)
		return b
	}

	b.options.AfterID = afterID
	return b
}

// Name fetches a tag by exact name.
func (b *TagsRequestBuilder) Name(name string) *TagsRequestBuilder {
	if name == "" {
		b.errors = append(b.errors, ErrEmptyTagName)
		return b
	}

	b.options.Name = name
	return b
}

// Names fetches tags by exact names separated by spaces.
func (b *TagsRequestBuilder) Names(names ...string) *TagsRequestBuilder {
	for _, name := range names {
		if name == "" {
			b.errors = append(b.errors, ErrEmptyTagName)
			return b
		}
	}

	b.options.Names = append(b.options.Names, names...)
	return b
}

// NamePattern fetches tags by SQL LIKE wildcard pattern.
func (b *TagsRequestBuilder) NamePattern(pattern string) *TagsRequestBuilder {
	if pattern == "" {
		b.errors = append(b.errors, ErrEmptyTagNamePattern)
		return b
	}

	b.options.NamePattern = pattern
	return b
}

// Order sets the tag sort direction.
func (b *TagsRequestBuilder) Order(order TagOrder) *TagsRequestBuilder {
	if order != Ascending && order != Descending {
		b.errors = append(b.errors, ErrUnknownTagOrder)
		return b
	}

	b.options.Order = order
	return b
}

// OrderBy sets the tag sort field.
func (b *TagsRequestBuilder) OrderBy(orderBy TagOrderBy) *TagsRequestBuilder {
	if orderBy != TagOrderByDate && orderBy != TagOrderByCount && orderBy != TagOrderByName {
		b.errors = append(b.errors, ErrUnknownTagOrderBy)
		return b
	}

	b.options.OrderBy = orderBy
	return b
}

// Find executes the request to the API and returns tags.
func (b *TagsRequestBuilder) Find() (Tags, error) {
	if len(b.errors) != 0 {
		err := errors.Join(b.errors...)
		return Tags{}, fmt.Errorf("invalid arguments: %w", err)
	}

	url, err := b.buildURL()
	if err != nil {
		return Tags{}, fmt.Errorf("failed to build url: %v", err)
	}

	tagsBytes, err := b.client.doRequest(url)
	if err != nil {
		return Tags{}, fmt.Errorf("failed to do get tags request: %v", err)
	}

	tags, err := unmarshalTags(tagsBytes)
	if err != nil {
		return Tags{}, fmt.Errorf("failed to unmarshal tags: %v", err)
	}

	return tags, nil
}

func (b *TagsRequestBuilder) buildURL() (string, error) {
	u, err := url.Parse(b.client.baseURL)
	if err != nil {
		return "", fmt.Errorf("can't parse base URL: %w", err)
	}

	q := u.Query()
	b.addOptions(&q)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

func (b *TagsRequestBuilder) addOptions(q *url.Values) {
	q.Set("s", "tag")

	id := strconv.Itoa(b.options.ID)
	if id != "0" {
		q.Set("id", id)
	}

	limit := strconv.Itoa(b.options.Limit)
	if limit != "0" {
		q.Set("limit", limit)
	}

	afterID := strconv.Itoa(b.options.AfterID)
	if afterID != "0" {
		q.Set("after_id", afterID)
	}

	if b.options.Name != "" {
		q.Set("name", b.options.Name)
	}

	if len(b.options.Names) != 0 {
		q.Set("names", strings.Join(b.options.Names, " "))
	}

	if b.options.NamePattern != "" {
		q.Set("name_pattern", b.options.NamePattern)
	}

	if b.options.Order != "" {
		q.Set("order", string(b.options.Order))
	}

	if b.options.OrderBy != "" {
		q.Set("orderby", string(b.options.OrderBy))
	}

	q.Set("user_id", b.client.UserID)
	q.Set("api_key", b.client.APIKey)
	q.Set("json", "1")
}

func unmarshalTags(tagsBytes []byte) (Tags, error) {
	if len(tagsBytes) == 0 {
		return Tags{}, nil
	}

	var tags Tags

	err := json.Unmarshal(tagsBytes, &tags)
	if err != nil {
		return Tags{}, fmt.Errorf("failed to unmarshal tags: %v", err)
	}

	return tags, nil
}
