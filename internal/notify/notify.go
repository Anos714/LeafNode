package notify

import (
	"fmt"

	"github.com/gen2brain/beeep"
)

// Send tries system notification, falls back to stdout.
func Send(title, msg string) {
	if err := beeep.Notify(title, msg, ""); err != nil {
		fmt.Printf("🔔 %s: %s\n", title, msg)
	}
}

// Beep plays a short alert sound (best effort).
func Beep() {
	_ = beeep.Beep(beeep.DefaultFreq, beeep.DefaultDuration)
}
