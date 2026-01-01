package main

import (
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"

	"network-automation/internal/auth"
	"network-automation/internal/config"
	"network-automation/internal/connect"
	"network-automation/internal/messaging"
	"network-automation/internal/search"
	"network-automation/internal/state"
)

func main() {
	fmt.Println("Starting automation")

	cfg := config.LoadConfig()

	url := launcher.New().Headless(false).MustLaunch()
	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage(cfg.LoginPage)
	time.Sleep(time.Second)

	auth.Login(page, cfg)
	time.Sleep(time.Second)

	search.OpenProfile(page)
	time.Sleep(time.Second)

	connect.Send(page)
	time.Sleep(time.Second)

	messaging.SendMessage(page, cfg)
	state.LogAction("Message sent")

	fmt.Println("Press ENTER to exit...")
	fmt.Scanln()

	fmt.Println("Automation finished")
}
