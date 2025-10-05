package main

import (
	"os"
	"restaurant/database"
	"restaurant/middleware"
	"restaurant/routes"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

var foodCollection *mongo.Collection

func init() {
	// Mongo client oluştur ve koleksiyonu aç
	client := database.DBinstance()
	foodCollection = database.OpenCollection(client, "food", "restaurantDB") // "restaurantDB" senin DB ismin
}

func main() {
port := os.Getenv("PORT")

if port == ""{
	port ="8080"
}

router := gin.New()
router.Use(gin.Logger())
routes.UserRoutes(router)
router.Use(middleware.Authentication())


routes.FoodRoutes(router)
routes.MenuRoutes(router)
routes.TableRoutes(router)
routes.OrderRoutes(router)
routes.OrderItemRoutes(router)
routes.InvoiceRoutes(router)

router.Run(":" + port)
}