package main

import (
	"fmt"
	"net/http"
	"sync"
)

func main() {
	fmt.Println(FetchStatus("https://google.com"))
}

/*
	func main() {
		cache := make(map[string]bool)
		mu := &sync.Mutex{}
		done := make(chan bool)
		go Crawl("https://golang.org/", 4, fetcher, done, cache, mu)
		<-done
	}
*/

func FetchStatus(url string) int {
	response, err := http.Get(url)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	defer response.Body.Close()
	return response.StatusCode
}

type Fetcher interface {
	// Fetch returns the body of URL and
	// a slice of URLs found on that page.
	Fetch(url string) (body string, urls []string, err error)
}

// Crawl uses fetcher to recursively crawl
// pages starting with url, to a maximum of depth.
func Crawl(url string, depth int, fetcher Fetcher, done chan bool, cache map[string]bool, mu *sync.Mutex) {
	defer func() { done <- true }()
	if depth <= 0 {
		return
	}
	mu.Lock()
	if cache[url] {
		mu.Unlock()
		return
	} else {
		cache[url] = true
	}
	mu.Unlock()
	body, urls, err := fetcher.Fetch(url)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("found: %s %q\n", url, body)
	ch := make(chan bool)
	started := 0
	for _, u := range urls {
		go Crawl(u, depth-1, fetcher, ch, cache, mu)
		started++
	}
	for i := 0; i < started; i++ {
		<-ch
	}
}

// fakeFetcher is a fetcher that returns canned results.
type fakeFetcher map[string]*fakeResult

type fakeResult struct {
	body string
	urls []string
}

func (f fakeFetcher) Fetch(url string) (string, []string, error) {
	if res, ok := f[url]; ok {
		return res.body, res.urls, nil
	}
	return "", nil, fmt.Errorf("not found: %s", url)
}

// fetcher is a populated fakeFetcher.
var fetcher = fakeFetcher{
	"https://golang.org/": &fakeResult{
		"The Go Programming Language",
		[]string{
			"https://golang.org/pkg/",
			"https://golang.org/cmd/",
		},
	},
	"https://golang.org/pkg/": &fakeResult{
		"Packages",
		[]string{
			"https://golang.org/",
			"https://golang.org/cmd/",
			"https://golang.org/pkg/fmt/",
			"https://golang.org/pkg/os/",
		},
	},
	"https://golang.org/pkg/fmt/": &fakeResult{
		"Package fmt",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
	"https://golang.org/pkg/os/": &fakeResult{
		"Package os",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
}
