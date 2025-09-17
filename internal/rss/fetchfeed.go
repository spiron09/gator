package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func FetchFeed(ctx context.Context, feedUrl string) (*RSSFeed,error) {
	
	client := http.Client{
		Timeout: 10*time.Second,
	}

	req, err := http.NewRequestWithContext(ctx,"GET",feedUrl,nil)

	if err != nil {
		return nil , err
	}

	req.Header.Set("User-Agent","gator")
	res, err := client.Do(req)
	if err != nil {
		return nil , err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil,fmt.Errorf("error occured with status code %v",res.StatusCode)
	}
	
	bytes , err := io.ReadAll(res.Body)
	if err != nil {
		return nil , err
	}

	rssfeed := RSSFeed{}

	err = xml.Unmarshal(bytes,&rssfeed)

	if err != nil {
		return nil,err
	}

	rssfeed.Channel.Title = html.UnescapeString(rssfeed.Channel.Title)
	rssfeed.Channel.Description = html.UnescapeString(rssfeed.Channel.Description)

	for i , rssItem := range rssfeed.Channel.Item {
		rssItem.Title = html.UnescapeString(rssItem.Title)
		rssItem.Description = html.UnescapeString(rssItem.Description)
		fmt.Printf("feed desc when feed is fetched: %v\n\n", rssItem.Description)
		rssfeed.Channel.Item[i] = rssItem
	}

	return &rssfeed , nil
}