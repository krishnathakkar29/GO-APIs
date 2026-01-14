package main

import (
	"log/slog"
	"os"
)

func main() {

	cfg := config{
		addr: ":8080",
		db:   dbConfig{},
	}

	app := application{
		config: cfg,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	slog.SetDefault(logger)

	if err := app.run(app.mount()); err != nil {
		slog.Error("server has failed", "error", err)
		os.Exit(1)
	}

}
