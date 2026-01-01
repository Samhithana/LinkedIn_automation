package behavior

import (
	"math/rand"
	"time"
)

func Pause() {
	time.Sleep(time.Duration(rand.Intn(1200)+500) * time.Millisecond)
}
