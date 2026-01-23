package model

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func (s *ZhuataofanScraper) ParseResults(html []byte) ([]SearchResult, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析HTML失败: %v", err)
	}

	var results []SearchResult

	doc.Find(".slist.cbox dl").Each(func(i int, sel *goquery.Selection) {
		result := SearchResult{}

		titleSel := sel.Find("dt a")
		result.Title = strings.TrimSpace(titleSel.Text())

		if href, exists := titleSel.Attr("href"); exists {
			if !strings.HasPrefix(href, "http") {
				result.Link = s.BaseURL + href
			} else {
				result.Link = href
			}
		}

		result.Description = strings.TrimSpace(sel.Find("dd p").Text())

		categorySel := sel.Find("dd span a").Last()
		result.Category = strings.TrimSpace(categorySel.Text())

		if catHref, exists := categorySel.Attr("href"); exists {
			if !strings.HasPrefix(catHref, "http") {
				result.CategoryURL = s.BaseURL + catHref
			} else {
				result.CategoryURL = catHref
			}
		}

		result.extractIDAndName()

		if result.Title != "" {
			results = append(results, result)
		}
	})

	return results, nil
}

func (r *SearchResult) extractIDAndName() {
	idRegex := regexp.MustCompile(`\b\d{17}[\dXx]\b`)
	if matches := idRegex.FindString(r.Description); matches != "" {
		r.IDNumber = matches
	}

	nameRegex := regexp.MustCompile(`[::]\s*([\p{Han}]{2,4})[,,]`)
	if matches := nameRegex.FindStringSubmatch(r.Description); len(matches) > 1 {
		r.Name = matches[1]
	}

	if r.Name == "" && r.Title != "" {
		title := strings.TrimPrefix(r.Title, "A级通缉令:")
		title = strings.TrimPrefix(title, "B级通缉令:")
		title = strings.TrimSpace(title)

		runes := []rune(title)
		if len(runes) >= 2 && len(runes) <= 4 {
			r.Name = title
		}
	}
}
