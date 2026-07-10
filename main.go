package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	page := 100
	subPage := 1

	content := fetchPage(page, subPage)

	formatted := formatResponseContent(content)

	fmt.Println(formatted)
}

func fetchPage(pageNum int, subPageNum int) string {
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

func formatResponseContent(content string) string {
	sp1 := strings.Split(content, "<pre>")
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
