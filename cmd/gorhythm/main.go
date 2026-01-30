// cmd/gorhythm/main.go

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/apcrz/go-rhythm/internal/adapters/input"
	"github.com/apcrz/go-rhythm/internal/adapters/storage"
	"github.com/apcrz/go-rhythm/internal/core/services"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nEncerrando... Aguarde salvar os dados.")
		cancel()
	}()

	keyboard, err := input.NewLinuxKeyboard()
	if err != nil {
		panic(err)
	}

	db, err := storage.NewSqliteRepo("gorhythm.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	tracker := services.NewTracker(keyboard, db)

	if err := tracker.Start(ctx); err != nil {
		fmt.Printf("Erro: %v\n", err)
	}

	fmt.Println("Tchau!")
}
