package main

import (
	"fmt"
	"github.com/richardjennings/lrac"
	"log"
	"os"
)

func main() {
	key := os.Getenv("LRAC_API_KEY")
	if key == "" {
		log.Fatal("Please set the LRAC_API_KEY environment variable")
	}
	c := lrac.NewClient(key)

	d, err := c.Datasets()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%#v\n", d)
}
