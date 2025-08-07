package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

func try(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "%s [out directory] [url]\n", filepath.Base(os.Args[0]))
		return
	}

	input := os.Args[2]
	resp, err := http.Get(input)
	try(err)
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	try(err)

	root, err := html.Parse(bytes.NewReader(body))
	try(err)

	var head *html.Node
	for d := range root.Descendants() {
		if d.Data == "head" {
			head = d
			break
		}
	}
	if head == nil {
		fmt.Fprintln(os.Stderr, "missing head node")
		return
	}

	var icons []string

	for c := range head.ChildNodes() {
		if c.Data == "link" {
			if slices.Contains(strings.Split(attr(c, "rel"), " "), "icon") {
				icons = append(icons, attr(c, "href"))
			}
		}
	}

	inputURL, err := url.Parse(input)
	try(err)

	if len(icons) == 0 {
		iconURL := url.URL{
			Scheme: "https",
			Host:   inputURL.Host,
			Path:   "favicon.ico",
		}
		icons = append(icons, iconURL.String())
	}

	outputDir := os.Args[1]

	count := map[string]int{}
	for _, icon := range icons {
		iconURL, err := url.Parse(icon)
		if err != nil {
			continue
		}
		ext := path.Ext(iconURL.Path)
		count[inputURL.Hostname()+ext]++
	}

	for _, icon := range icons {
		iconURL, err := url.Parse(icon)
		if err != nil {
			continue
		}
		iconURL.Scheme = "https"
		if iconURL.Hostname() == "" {
			iconURL.Host = inputURL.Host
		}

		var outputPath string
		ext := path.Ext(iconURL.Path)
		if count[inputURL.Hostname()+ext] > 1 {
			base := path.Base(iconURL.Path)
			outputPath = filepath.Join(outputDir, inputURL.Hostname()+"+"+base)
		} else {
			outputPath = filepath.Join(outputDir, inputURL.Hostname()+ext)
		}

		fmt.Println("get", iconURL.String())
		resp, err := http.Get(iconURL.String())
		if err != nil {
			fmt.Println("\terr", err)
			continue
		}

		if resp.StatusCode >= 300 {
			fmt.Println("\tstatus", resp.StatusCode)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Println("\terr", err)
			continue
		}
		if err := os.WriteFile(outputPath, body, 0666); err != nil {
			continue
		}
		fmt.Println("\twrote", outputPath)
	}
}
