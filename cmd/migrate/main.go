package main

import (
	"flag"
	"log"

	"prompt-generation-api/config"
	"prompt-generation-api/internal/database"
	"prompt-generation-api/internal/database/migrations"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	var action string
	flag.StringVar(&action, "action", "migrate", "Action to perform: migrate, drop, seed, fresh")
	flag.Parse()

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	db := database.GetDB()

	switch action {
	case "migrate":
		log.Println("Running migrations...")
		if err := migrations.Migrate(db); err != nil {
			log.Fatal("Migration failed: ", err)
		}
		log.Println("✓ Migrations completed successfully")

	case "drop":
		log.Println("Dropping all tables...")
		if err := migrations.Drop(db); err != nil {
			log.Fatal("Drop failed: ", err)
		}
		log.Println("✓ All tables dropped successfully")

	case "seed":
		log.Println("Seeding database...")
		if err := migrations.Seed(db); err != nil {
			log.Fatal("Seed failed: ", err)
		}
		log.Println("✓ Database seeded successfully")

	case "fresh":
		log.Println("Running fresh migration (drop + migrate + seed)...")
		if err := migrations.Drop(db); err != nil {
			log.Fatal("Drop failed: ", err)
		}
		log.Println("✓ Tables dropped")

		if err := migrations.Migrate(db); err != nil {
			log.Fatal("Migration failed: ", err)
		}
		log.Println("✓ Migrations completed")

		if err := migrations.Seed(db); err != nil {
			log.Fatal("Seed failed: ", err)
		}
		log.Println("✓ Database seeded")
		log.Println("✓ Fresh migration completed successfully")

	default:
		log.Fatalf("Unknown action: %s. Available actions: migrate, drop, seed, fresh", action)
	}
}
