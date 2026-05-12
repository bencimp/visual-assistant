package ai

import (
	"context"
	"hash/fnv"
	"strings"
	"time"
)

var responses = []string{
	"a picture of will smith eating spaghetti",
	"another picture of will smith eating spaghetti",
	"yet another picture of will smith eating spaghetti",
	"a picture of the fresh prince eating spaghetti",
	"a picture of jada pinkett smith's husband eating spaghetti",
	"a picture of the guy that slapped chris rock eating spaghetti",
}

func Generate(imageID, prompt string) string {
	h := fnv.New32a()
	h.Write([]byte(prompt))
	return responses[h.Sum32()%uint32(len(responses))]
}

func GenerateStream(ctx context.Context, imageID, prompt string) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for _, word := range strings.Fields(Generate(imageID, prompt)) {
			select {
			case <-ctx.Done():
				return
			case ch <- word + " ":
			}
			time.Sleep(60 * time.Millisecond)
		}
	}()
	return ch
}
