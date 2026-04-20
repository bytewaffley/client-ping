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
)

func main() {
	// Load Environment Variables
	if err := godotenv.Load(); err != nil {
		log.Println("Info: .env file not found, using system env")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3030"
	}

	// Inisialisasi Service & Handler
	// notionSvc := service.NewNotionService()
	// contactHandle := handler.NewContactHandler(notionSvc)

	// Routing
	mux := http.NewServeMux()
	// mux.HandleFunc("POST /api/v1/contact", contactHandle.SubmitContact)
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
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

	// Menunggu sinyal berhenti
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