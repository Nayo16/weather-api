// package main

// import (
// 	"log"
// 	"os"

// 	"weather-api/database"
// 	"weather-api/routes"
// 	"weather-api/handlers"

// 	"github.com/gin-gonic/gin"
// 	"github.com/joho/godotenv"
// )

// func main() {
// 	// Load env
// 	if err := godotenv.Load(); err != nil {
// 		log.Fatal("Error loading .env file")
// 	}

// 	// Connect DB
// 	database.Connect()

// 	// Setup Gin
// 	r := gin.Default()

// 	//port := os.Getenv("PORT")
// 	//if port == "" {
// 	//	port = "8080"
// 	//}

// 	//r.Run(":" + port)
// 	//r := routes.SetupRouter()

// 	r.Run(":8080")
// }

package main

import (
	"log"

	"weather-api/database"
	"weather-api/routes"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	database.Connect()

	r := routes.SetupRouter()

	r.Run(":8082")

}
