package main

import ( 
	"fmt"
)

func main() {
	feeds := []string {
		"https://blog.golang.org/feed.atom",
		"https://hnrss.org/frontpage",
	}

	fmt.Println("RSS Aggregator starting...")
	fmt.Println("Configured feeds:")

	for i, feed := range feeds {
		fmt.Printf( "%d. %s\n", i+1 , feed)
	}

}