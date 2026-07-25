package scraper

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Announcement struct {
	ID      int
	Title   string
	URL     string
	Date    time.Time
	Summary string
}

const baseURL = "https://sdh.uit.edu.vn/thong-bao-chung"

func FetchAll() ([]Announcement, error) {
	return fetchPage(baseURL)
}

func fetchPage(pageURL string) ([]Announcement, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}
	res, err := client.Get(pageURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch page: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var announcements []Announcement

	doc.Find("article.node-baiviet").Each(func(i int, s *goquery.Selection) {
		a := Announcement{}

		idStr, exists := s.Attr("id")
		if exists {
			parts := strings.Split(idStr, "-")
			if len(parts) > 1 {
				id, err := strconv.Atoi(parts[len(parts)-1])
				if err == nil {
					a.ID = id
				}
			}
		}

		linkSel := s.Find("h2 a")
		if linkSel.Length() > 0 {
			a.Title = strings.TrimSpace(linkSel.Text())
			href, _ := linkSel.Attr("href")
			if href != "" {
				if strings.HasPrefix(href, "/") {
					a.URL = "https://sdh.uit.edu.vn" + href
				} else {
					a.URL = href
				}
			}
		}

		s.Find(".submitted span").Each(func(_ int, span *goquery.Selection) {
			content, exists := span.Attr("content")
			if exists {
				parsed, err := time.Parse(time.RFC3339, content)
				if err == nil {
					a.Date = parsed
				}
			}
		})

		a.Summary = strings.TrimSpace(s.Find(".field-name-body .field-item").First().Text())

		if a.ID > 0 && a.Title != "" {
			announcements = append(announcements, a)
		}
	})

	return announcements, nil
}

func FetchNew() ([]Announcement, error) {
	return FetchAll()
}
