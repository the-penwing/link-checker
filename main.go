// Command line link checker, prints unique links found on a web page.
package main

import (
	"context"
	"fmt"
	"io"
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

	client := &http.Client{Timeout: requestTimeout}

	links := collectLinks(baseURL, rootNode)
	for _, r := range checkAll(client, links) {
		if isBroken(r.status, r.err) {
			if r.err != nil {
				fmt.Printf("Link: %s Error: %s\n", r.link, r.err)
			} else {
				fmt.Printf("Link: %s, Status: %d\n", r.link, r.status)
			}
		}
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

func checkStatus(client *http.Client, target string) (int, error) {
	status, err := makeRequest(client, http.MethodHead, target)
	if err == nil && !isBroken(status, nil) {
		return status, nil
	}

	/*
		HEAD is an optimisation; that can yield different results to GET,
		confirm all failures with GET
	*/
	return makeRequest(client, http.MethodGet, target)
}

func makeRequest(client *http.Client, method, target string) (int, error) {
	req, err := http.NewRequestWithContext(context.Background(), method, target, http.NoBody)
	if err != nil {
		return 0, fmt.Errorf("building request for %s: %w", target, err)
	}

	req.Header.Set("User-Agent", "link-checker/0.1")

	response, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("fetching %s: %w", target, err)
	}

	defer func() { _ = response.Body.Close() }()

	_, _ = io.Copy(io.Discard, response.Body)

	return response.StatusCode, nil
}

const (
	statusOKMin = 200
	statusOKMax = 299
)

func isBroken(status int, err error) bool {
	switch {
	case err != nil:
		return true
	case status < statusOKMin:
		return true
	case status > statusOKMax:
		return true
	default:
		return false
	}
}

type result struct {
	err    error
	link   string
	status int
}

const workerCount = 8

func checkAll(client *http.Client, links []string) []result {
	jobs := make(chan string)
	results := make(chan result, len(links))

	for range workerCount {
		go func() {
			for link := range jobs {
				status, err := checkStatus(client, link)
				results <- result{link: link, status: status, err: err}
			}
		}()
	}

	for _, link := range links {
		jobs <- link
	}

	close(jobs)

	found := make([]result, 0, len(links))
	for range links {
		found = append(found, <-results)
	}

	return found
}
