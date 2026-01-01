package messaging

import (
	"github.com/go-rod/rod"
	"network-automation/internal/config"
)

func SendMessage(page *rod.Page, cfg config.Config) {
	page.MustNavigate(cfg.MessagePage)
	page.MustElement("#msg").MustInput("Hello! Nice to connect with you.")
}
