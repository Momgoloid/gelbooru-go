package main

import (
	"fmt"
	"log"

	"github.com/Momgoloid/gelbooru-go/gelbooru"
)

func main() {
	userID := ""
	apiKey := ""
	gbClient := gelbooru.NewClient(userID, apiKey)

	posts, err := gbClient.Posts().Find()
	if err != nil {
		log.Printf("can't find posts: %v", err)
	}

	fmt.Println(len(posts.Posts))
}
