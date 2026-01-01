package state

import (
	"os"
	"time"
)

func LogAction(action string) {
	f, err := os.OpenFile("actions.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	entry := time.Now().Format("2006-01-02 15:04:05") + " - " + action + "\n"
	f.WriteString(entry)
}
