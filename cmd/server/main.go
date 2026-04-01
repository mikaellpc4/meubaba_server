package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/mikaellpc4/meubaba_server/migrations"
	"github.com/mikaellpc4/meubaba_server/modules/arenas"
	"github.com/mikaellpc4/meubaba_server/modules/cameras"
	"github.com/mikaellpc4/meubaba_server/modules/fields"
	"github.com/mikaellpc4/meubaba_server/modules/game"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system default envs")
	}

	dsn := fmt.Sprintf("host=localhost port=5432 user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Cannot connect to DB:", err)
	}
	defer db.Close()

	if err := migrations.RunMigrations(db); err != nil {
		log.Fatal("Migration failed:", err)
	}

	r := gin.Default()

	arenas.Init(r, db)
	fields.Init(r, db)
	cameraService, _ := cameras.Init(r, db)
	game.Init(r, db, cameraService)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
