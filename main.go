package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func main() {
	baseUrl, err := url.Parse("https://golang.org")
	if err != nil {
		fmt.Println(err)
		return
	}
	rootNode, err := fetchParse(baseUrl.String())
	if err != nil {
		fmt.Println(err)
		return
	}
	links := visit(rootNode, nil)
	seen := make(map[string]bool)
	for _, l := range links {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		full, err := absolute(baseUrl, l)
		if err != nil {
			continue
		}
		if seen[full] {
			continue
		}
		seen[full] = true
		fmt.Println(full)
	}
}

func fetchStatus(target string) (statusCode int, err error) {
	response, err := http.Get(target)
	if err != nil {
		return
	}
	defer response.Body.Close()
	return response.StatusCode, nil
}

func fetchParse(target string) (rootNode *html.Node, err error) {
	response, err := http.Get(target)
	if err != nil {
		return
	}
	defer response.Body.Close()
	root, err := html.Parse(response.Body)
	if err != nil {
		return
	}
	return root, nil
}

func absolute(base *url.URL, link string) (absoluteUrl string, err error) {
	parsedUrl, err := url.Parse(link)
	if err != nil {
		return
	}
	fullUrl := base.ResolveReference(parsedUrl)
	return fullUrl.String(), nil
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
