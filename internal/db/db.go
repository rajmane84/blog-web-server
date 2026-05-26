package db

import (
	"context"
	"log"
	"time"

	"github.com/rajmane84/go-blog-web-server/internal/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectMongo(cfg *config.Config) {

	serverAPI := options.ServerAPI(options.ServerAPIVersion1)

	opts := options.Client().
		ApplyURI(cfg.DATABASE_URL).
		SetServerAPIOptions(serverAPI)

	client, err := mongo.Connect(
		context.Background(),
		opts,
	)

	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	err = client.Ping(ctx, nil)

	if err != nil {
		log.Fatal("MongoDB ping failed:", err)
	}

	log.Println("Connected to MongoDB")

	DB = client.Database("myapp")
}