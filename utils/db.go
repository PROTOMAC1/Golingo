package utils

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	_ "github.com/lib/pq"
)

func ConnectMongo() *mongo.Client {
    client, err := mongo.NewClient(options.Client().ApplyURI(os.Getenv("MONGO_URI")))
    if err != nil {
        log.Fatal("MongoDB client creation failed:", err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    err = client.Connect(ctx)
    if err != nil {
        log.Fatal("MongoDB connection failed:", err)
    }
    return client
}

func ConnectPostgres() *sql.DB {
	db, err := sql.Open("postgres", os.Getenv("POSTGRES_URI"))
	if err != nil {
		log.Fatal("Postgres error:", err)
	}
	return db
}

func EnsureTenant(db *sql.DB, tenant string) {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS tenants (
		id SERIAL PRIMARY KEY,
		tenant_name TEXT,
		created_at TIMESTAMP DEFAULT NOW()
	)`)
	if err != nil {
		log.Println("Error creating tenants table:", err)
		return
	}

	var exists bool
	err = db.QueryRow(`SELECT EXISTS (SELECT 1 FROM tenants WHERE tenant_name = $1)`, tenant).Scan(&exists)
	if err != nil {
		log.Println("Error checking tenant existence:", err)
		return
	}

	if !exists {
		_, err = db.Exec(`INSERT INTO tenants (tenant_name) VALUES ($1)`, tenant)
		if err != nil {
			log.Println("Error inserting tenant:", err)
		}
	}

}

func InsertToTenantDB(client *mongo.Client, dbName, filename, fullText, summary string, uploadedAt time.Time) {
	collection := client.Database(dbName).Collection("pdf_summaries")
	collection.InsertOne(context.TODO(), bson.M{
		"file_name":   filename,
		"full_text":   fullText,
		"summary":     summary,
		"uploaded_at": uploadedAt,
	})
}
