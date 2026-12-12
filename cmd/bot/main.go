package main

import (
	"flag"

	"tpc-discord-bot/internal/bot"
)

func main() {
	flag.Parse()
	bot.Run()
}
