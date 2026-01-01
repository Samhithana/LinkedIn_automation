package search

import "github.com/go-rod/rod"

func OpenProfile(page *rod.Page) {
	page.MustElement("a").MustClick()
}
