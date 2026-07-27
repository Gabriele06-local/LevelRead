package rss

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/levelread/backend/internal/kv"
	"github.com/mmcdole/gofeed"
)

type Item struct {
	Title       string
	Description string
	Link        string
}

type Fetcher struct {
	urls   []string
	parser *gofeed.Parser
	cache  *Cache
}

func NewFetcher(kvClient *kv.Client) *Fetcher {
	feeds := os.Getenv("RSS_FEED_URLS")
	urls := strings.Split(feeds, ",")
	if len(urls) == 0 || (len(urls) == 1 && urls[0] == "") {
		urls = []string{
			"https://feeds.bbci.co.uk/news/world/rss.xml",
			"https://feeds.reuters.com/reuters/worldNews",
		}
	}

	return &Fetcher{
		urls:   urls,
		parser: gofeed.NewParser(),
		cache:  NewCache(kvClient, 60*time.Second),
	}
}

func (f *Fetcher) Fetch() ([]Item, error) {
	if cached, ok := f.cache.Get(); ok {
		slog.Debug("rss cache hit")
		return cached, nil
	}

	for _, url := range f.urls {
		url = strings.TrimSpace(url)
		if url == "" {
			continue
		}

		feed, err := f.parser.ParseURL(url)
		if err != nil {
			slog.Warn("rss feed failed", "url", url, "error", err)
			continue
		}

		if len(feed.Items) == 0 {
			continue
		}

		var items []Item
		for _, item := range feed.Items {
			if len(items) >= 5 {
				break
			}
			desc := ""
			if item.Description != "" {
				desc = stripHTML(item.Description)
			}
			items = append(items, Item{
				Title:       item.Title,
				Description: desc,
				Link:        item.Link,
			})
		}

		if len(items) > 0 {
			f.cache.Set(items)
			return items, nil
		}
	}

	return nil, fmt.Errorf("all RSS feeds failed")
}

func stripHTML(s string) string {
	var result strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			result.WriteRune(r)
		}
	}
	return result.String()
}
