package main

import (
	"fmt"
	"golang.org/x/term"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) > 1 {
		basicMode()
		return
	}

	interactiveMode()
}

func interactiveMode() {
	initRaw()
	clearScreen()
	printTtv(100)

	stringBuffer := ""

	// Listen to keys
	for {
		b := make([]byte, 1)
		_, err := os.Stdin.Read(b)
		if err != nil {
			fmt.Println(err)
			return
		}

		c := string(b[0])
		fmt.Printf("the char %q was hit\n", c)

		if c == "q" || c == "\x03" {
			os.Exit(0)
		}

		if _, err := strconv.Atoi(c); err == nil {
			stringBuffer += c
			clearScreen()
			fmt.Print(stringBuffer)
		}

		if c == "\r" {
			fmt.Println(stringBuffer)
			clearScreen()
			buf, _ := strconv.Atoi(stringBuffer)
			printTtv(buf)
			stringBuffer = ""
		}
	}
}

func initRaw() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func printTtv(page int) {
	content := fetchPage(page, 1)

	subPagesCount := getSubPagesCount(content)
	formatted := formatResponseContent(content)
	fmt.Println(formatted)

	fmt.Printf("Alasivu %d/%d", 1, subPagesCount)
}

func basicMode() {
	page, subPage := getPageFromArgs()
	content := fetchPage(page, subPage)

	subPagesCount := getSubPagesCount(content)
	formatted := formatResponseContent(content)
	fmt.Println(formatted)

	fmt.Printf("Alasivu %d/%d", subPage, subPagesCount)
}

func getPageFromArgs() (page int, subPage int) {
	page = 100
	subPage = 1

	args := os.Args[1:]

	if len(args) >= 1 {
		page, _ = strconv.Atoi(args[0])
	}

	if len(args) >= 2 {
		subPage, _ = strconv.Atoi(args[1])
	}

	return page, subPage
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

func getSubPagesCount(rawContent string) int {
	sp1 := strings.Split(rawContent, "<p>Alasivut: ")
	sp2 := strings.Split(sp1[1], "</p>")
	cleaned := removeHtml(sp2[0])
	trimmed := strings.TrimSpace(cleaned)
	parsed, _ := strconv.Atoi(trimmed[len(trimmed)-1:])
	return parsed
}
