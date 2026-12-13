// Command line link checker, prints unique links found on a web page.
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const requestTimeout = 10 * time.Second

func main() {
	baseURL, err := url.Parse("https://golang.org")
	if err != nil {
		fmt.Println(err)

		return
	}

	rootNode, err := fetchParse(baseURL.String())
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, link := range collectLinks(baseURL, rootNode) {
		fmt.Println(link)
	}
}

func collectLinks(base *url.URL, root *html.Node) []string {
	links := visit(root, nil)
	seen := make(map[string]bool)

	var result []string

	for _, link := range links {
		if link == "" || strings.HasPrefix(link, "#") {
			continue
		}

		full, err := absolute(base, link)
		if err != nil {
			continue
		}

		if seen[full] {
			continue
		}

		seen[full] = true
		result = append(result, full)
	}

	return result
}

func fetchParse(target string) (*html.Node, error) {
	client := &http.Client{Timeout: requestTimeout}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("building request for %s: %w", target, err)
	}

	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", target, err)
	}

	defer func() { _ = response.Body.Close() }()

	root, err := html.Parse(response.Body)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", target, err)
	}

	return root, nil
}

func absolute(base *url.URL, link string) (string, error) {
	parsedURL, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("parsing link %s: %w", link, err)
	}

	fullURL := base.ResolveReference(parsedURL)

	return fullURL.String(), nil
}

func visit(n *html.Node, links []string) []string {
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, a := range n.Attr {
			if a.Key == "href" {
				links = append(links, a.Val)
			}
		}
	}

	c := n.FirstChild
	for c != nil {
		links = visit(c, links)
		c = c.NextSibling
	}

	return links
}
