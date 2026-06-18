# gelbooru-go

Go client for the Gelbooru DAPI.

## Install

```sh
go get github.com/Momgoloid/gelbooru-go
```

## Authentication

Create a client with your Gelbooru `user_id` and `api_key`.

```go
client := gelbooru.NewClient("USER_ID", "API_KEY")
```

Gelbooru may throttle or reject unauthenticated requests. You can find both values in your Gelbooru account settings.

## Posts

```go
package main

import (
	"fmt"
	"log"

	"github.com/Momgoloid/gelbooru-go/gelbooru"
)

func main() {
	client := gelbooru.NewClient("USER_ID", "API_KEY")

	posts, err := client.Posts().
		Tags("1girl", "green_eyes").
		BlackList("skirt").
		FilterAI().
		Rating(gelbooru.General).
		Where(gelbooru.FilterByScore, gelbooru.GreaterEqual, 10).
		SortBy(gelbooru.SortByScore).
		Desc().
		Limit(20).
		PageNumber(1).
		Find()
	if err != nil {
		log.Fatal(err)
	}

	for _, post := range posts.Posts {
		fmt.Println(post.ID, post.FileURL)
	}
}
```

Supported post options:

| Builder method | Gelbooru query behavior |
| --- | --- |
| `PostID(id)` | Sets `id` for one post. |
| `Limit(n)` | Sets `limit`; values must be `1..1000`. |
| `PageNumber(n)` | Sets `pid`. |
| `ChangeID(id)` | Sets `cid`. |
| `Deleted()` | Sets `deleted=show`. |
| `LastID(id)` | Sets `last_id`; this is useful with deleted-image queries. |
| `Tags(tags...)` | Adds normal search tags. |
| `BlackList(tags...)` | Adds excluded tags as `-tag`. |
| `FilterAI()` | Adds `-ai_generated`. |
| `Rating(r)` | Adds `rating:<value>`. |
| `ParentPostID(id)` | Adds `parent:<id>`. |
| `Where(field, op, value)` | Adds numeric meta filters such as `score:>=10`. |
| `SortBy(field).Asc()` | Adds `sort:<field>:asc`. |
| `SortBy(field).Desc()` | Adds `sort:<field>:desc`. |
| `SortRandom()` | Adds `sort:random`. |
| `SortRandomSeed(seed)` | Adds `sort:random:<seed>`; seed must be `0..10000`. |

## Comments

```go
comments, err := client.Comments().
	PostID(14234244).
	Find()
if err != nil {
	log.Fatal(err)
}
```

Supported comment options:

| Builder method | Gelbooru query behavior |
| --- | --- |
| `PostID(id)` | Sets `post_id`. |

## Tags

```go
tags, err := client.Tags().
	NamePattern("%cat%").
	OrderBy(gelbooru.TagOrderByCount).
	Order(gelbooru.Descending).
	Limit(25).
	Find()
if err != nil {
	log.Fatal(err)
}
```

Supported tag options:

| Builder method | Gelbooru query behavior |
| --- | --- |
| `ID(id)` | Sets `id`. |
| `Limit(n)` | Sets `limit`; values must be `1..1000`. |
| `AfterID(id)` | Sets `after_id`. |
| `Name(name)` | Sets `name`. |
| `Names(names...)` | Sets `names` as a space-separated list. |
| `NamePattern(pattern)` | Sets `name_pattern`. |
| `OrderBy(field)` | Sets `orderby`; supported values are `date`, `count`, `name`. |
| `Order(order)` | Sets `order`; supported values are `ASC` and `DESC`. |

## Unsupported Endpoints

Implemented:

- posts
- comments
- tags

Not implemented yet:

- users
- pools
- favorites
- notes

## Testing

The package tests cover request builder validation, query encoding, and response unmarshalling without calling the live Gelbooru API.

Examples that call `Find()` require network access and valid Gelbooru credentials.

## Search Syntax

Local Gelbooru references:

- [`docs/gelbooru/api.md`](docs/gelbooru/api.md)
- [`docs/gelbooru/search.md`](docs/gelbooru/search.md)
- [`docs/gelbooru/cheatsheet.md`](docs/gelbooru/cheatsheet.md)
