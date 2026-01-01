package connect

import (
	"github.com/go-rod/rod"
	"network-automation/internal/behavior"
	"network-automation/internal/state"
)

func Send(page *rod.Page) {
	behavior.Pause()
	page.MustElement("#connect").MustClick()
	state.LogAction("Connection request sent")
}
