package gofeedandroid

import (
	"bytes"
	"encoding/json"

	"github.com/mmcdole/gofeed/v2"
)

func parseBytes(fb []byte) ([]byte, error) {
	parsedFeed, err := gofeed.Parse(bytes.NewReader(fb))
	if err != nil {
		return nil, err
	}

	for i := range parsedFeed.Items {
		if parsedFeed.Items[i].Content == "" {
			if content := parsedFeed.Items[i].Extensions.Value("", "content"); content != "" {
				parsedFeed.Items[i].Content = content
			}
		}
	}

	return json.Marshal(parsedFeed)
}
