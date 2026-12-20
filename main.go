package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"golang.org/x/net/html"
)

const baseURL = "https://go.dev" //imma change this later

func findLinks(n *html.Node) []string {
	var vals []string
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, attr := range n.Attr {
			if attr.Key == "href" {
				vals = append(vals, attr.Val)
			}
		}
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		childLinks := findLinks(child)
		vals = append(vals, childLinks...)
	}
	return vals
}
func resolveLinks(base *url.URL, href string) (string, error) {
	rel, err := url.Parse(href)
	if err != nil {
		return "", err
	}
	absurl := base.ResolveReference(rel)
	return absurl.String(), nil
}
func main() {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	res, err := client.Get(baseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "unexpected status: %d\n", res.StatusCode)
		return
	}
	node, err := html.Parse(res.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	links := findLinks(node)
	base, err := url.Parse(baseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	for _, val := range links {
		absurl, err := resolveLinks(base, val)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		fmt.Println(absurl)
	}
}
