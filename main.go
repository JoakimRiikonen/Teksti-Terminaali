package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func main() {
	page, subPage := getPageFromArgs()
	content := fetchPage(page, subPage)

	subPagesCount := getSubPagesCount(content)

	formatted := formatResponseContent(content)
	fmt.Println(formatted)

	fmt.Printf("Alasivu %d/%d", subPage, subPagesCount)
}

func getPageFromArgs() (page int64, subPage int64) {
	page = 100
	subPage = 1

	args := os.Args[1:]

	if len(args) >= 1 {
		page, _ = strconv.ParseInt(args[0], 10, 64)
	}

	if len(args) >= 2 {
		subPage, _ = strconv.ParseInt(args[1], 10, 64)
	}

	return page, subPage
}

func fetchPage(pageNum int64, subPageNum int64) string {
	urlFmt := "https://yle.fi/tekstitv/txt/%d_%04d.htm"
	url := fmt.Sprintf(urlFmt, pageNum, subPageNum)

	res, err := http.Get(url)
	resBody, err := io.ReadAll(res.Body)

	if err != nil {
		fmt.Println("ERROR!")
		fmt.Println(err)
	}

	return string(resBody)
}

func formatResponseContent(rawContent string) string {
	sp1 := strings.Split(rawContent, "<pre>")
	sp2 := strings.Split(sp1[1], "</pre>")

	s := sp2[0]

	s = strings.Replace(s, "&auml;", "ä", -1)
	s = strings.Replace(s, "&Auml;", "Ä", -1)
	s = strings.Replace(s, "&ouml;", "ö", -1)
	s = strings.Replace(s, "&Ouml;", "Ö", -1)
	s = strings.Replace(s, "&amp;", "&", -1)
	s = strings.Replace(s, "&nbsp;", "", -1)
	s = removeHtml(s)

	return s
}

func replaceHtmlCodes(content string) string {
	s := strings.Replace(content, "&auml;", "ä", -1)
	s = strings.Replace(s, "&Auml;", "Ä", -1)
	s = strings.Replace(s, "&ouml;", "ö", -1)
	s = strings.Replace(s, "&Ouml;", "Ö", -1)
	s = strings.Replace(s, "&amp;", "&", -1)
	s = strings.Replace(s, "&nbsp;", "", -1)

	return s
}

func removeHtml(html string) string {
	s := html
	for {
		sp1 := strings.SplitN(s, "<", 2)
		if len(sp1) == 1 {
			return sp1[0]
		}

		sp2 := strings.SplitN(sp1[1], ">", 2)
		s = sp1[0] + sp2[1]
	}
}

func getSubPagesCount(rawContent string) int64 {
	sp1 := strings.Split(rawContent, "<p>Alasivut: ")
	sp2 := strings.Split(sp1[1], "</p>")
	cleaned := removeHtml(sp2[0])
	trimmed := strings.TrimSpace(cleaned)
	parsed, _ := strconv.ParseInt(trimmed[len(trimmed)-1:], 10, 64)
	return parsed
}
