package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func DBinstance() *mongo.Client {

	MongoDb := "mongodb://localhost:27017"
	fmt.Print(MongoDb)

// Connect direkt client ile
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(MongoDb))
	if err != nil {
		log.Fatal("Error connecting to Mongo:", err)
	}
// Bağlantıyı test et
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Could not ping Mongo:", err)
	}

	fmt.Println("MongoDB connected!")
	return client
}

// Koleksiyon açma fonksiyonu
func OpenCollection(client *mongo.Client, collectionName string, dbName string) *mongo.Collection {
	return client.Database(dbName).Collection(collectionName)
}