package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Todo model
type Todo struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var DB *gorm.DB

func initDB() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file detected. Using OS environment variables.")
	}

	// Get DB values from environment
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	ssl := os.Getenv("DB_SSL")
	timezone := os.Getenv("DB_TIMEZONE")

	// Create DSN
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		host, user, password, dbname, port, ssl, timezone,
	)

	// Connect DB
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&Todo{}); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	DB = db
	fmt.Println("Database connected successfully")
}

func main() {
	initDB()

	app := fiber.New()

	api := app.Group("/api")
	api.Get("/todos", getTodos)
	api.Get("/todos/:id", getTodo)
	api.Post("/todos", createTodo)
	api.Put("/todos/:id", updateTodo)
	api.Delete("/todos/:id", deleteTodo)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func getTodos(c *fiber.Ctx) error {
	var todos []Todo
	if err := DB.Find(&todos).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "could not fetch todos"})
	}
	return c.JSON(todos)
}

func getTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	var todo Todo
	if err := DB.First(&todo, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "todo not found"})
	}
	return c.JSON(todo)
}

func createTodo(c *fiber.Ctx) error {
	var input Todo
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	todo := Todo{Title: input.Title, Done: input.Done}
	if err := DB.Create(&todo).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "could not create todo"})
	}
	return c.Status(201).JSON(todo)
}

func updateTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	var todo Todo
	if err := DB.First(&todo, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "todo not found"})
	}

	var input Todo
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	todo.Title = input.Title
	todo.Done = input.Done

	if err := DB.Save(&todo).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "update failed"})
	}

	return c.JSON(todo)
}

func deleteTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := DB.Delete(&Todo{}, id).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "delete failed"})
	}
	return c.SendStatus(204)
}
