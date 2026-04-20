package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/wafley/client-ping/internal/app"
	"github.com/wafley/client-ping/internal/handler"
	"github.com/wafley/client-ping/internal/service"
)

func loadEnv() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file, relying on system environment variables")
	}
}

func main() {
	// Load Environment Variables
	loadEnv()

	// Get values ​​from Environment after godotenv is loaded
    port := os.Getenv("PORT")
    if port == "" {
        port = "3030"
    }

    notionToken := os.Getenv("NOTION_TOKEN")
    notionDbID := os.Getenv("NOTION_DATABASE_ID")

    // Basic validation so that the program does not run if the token is empty
    if notionToken == "" || notionDbID == "" {
        log.Fatal("NOTION_TOKEN dan NOTION_DATABASE_ID harus diisi di .env")
    }

    // --- WIRING INITIALIZATION --- //
    // Service (Secret inject from main)
    notionSvc := service.NewNotionService(notionToken, notionDbID)

    // Dispatcher (Connect service to worker, then run it!)
    dispatcher := app.NewDispatcher(notionSvc)
    dispatcher.Run() // PENTING: Worker mulai jalan di background

    // Handler (Give dispatcher to handler)
    contactHandle := handler.NewContactHandler(dispatcher)

    // --- ROUTING --- //
    mux := http.NewServeMux()
    mux.HandleFunc("POST /api/contact", contactHandle.SubmitContact)
    mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        fmt.Fprintln(w, "OK")
    })

	// Server Cofiguration
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful Shutdown
	// Create a channel to listen for interrupt signals (Ctrl+C)
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		fmt.Printf("Server running on port %s\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %s\n", err)
		}
	}()

	// Waiting for the stop signal
	<-done
	fmt.Println("\nStopping the server...")

	// Gives 5 seconds to complete the remaining requests.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server Shutdown Failed: %+v", err)
	}

	fmt.Println("Server stopped safely.")
}