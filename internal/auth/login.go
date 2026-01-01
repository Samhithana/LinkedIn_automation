package auth

import (
	"github.com/go-rod/rod"
	"network-automation/internal/behavior"
	"network-automation/internal/config"
)

func Login(page *rod.Page, cfg config.Config) {
	page.MustElement("#email").MustInput(cfg.Email)
	behavior.Pause()

	page.MustElement("#password").MustInput(cfg.Password)
	behavior.Pause()

	page.MustElement("#login").MustClick()
}
