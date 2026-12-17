package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	bot "axxiom/internal"
	"axxiom/internal/config"
)

func main() {
	cfg := config.Load()

	discordBot, err := bot.NewBot(cfg.Discord)
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go discordBot.Start()

	<-ctx.Done()
	stop()

	discordBot.Close()
}
