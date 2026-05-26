package main

import (
	"log"
	"github.com/rajmane84/go-blog-web-server/internal/config"
	"github.com/rajmane84/go-blog-web-server/internal/db"
	"github.com/rajmane84/go-blog-web-server/internal/server"
)

func main() {
    // Load environment variables
    cfg := config.LoadConfig();

    // Connect to MongoDB
    db.ConnectMongo(cfg);

    // Create server instance
	srv := server.New(cfg);

    // Start HTTP server
	err := srv.Start();

    if err != nil {
		log.Fatal("Failed to start server:", err)
	}

}
