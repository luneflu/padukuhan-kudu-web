// Command vapid prints a fresh VAPID key pair for the Web Push config.
package main

import (
	"fmt"
	"log"

	webpush "github.com/SherClockHolmes/webpush-go"
)

func main() {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("VAPID_PUBLIC=" + public)
	fmt.Println("VAPID_PRIVATE=" + private)
}
