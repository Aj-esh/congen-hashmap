package routes

import (
	"github.com/gin-gonic/gin"
	"backend/internals/handlers"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	loc := api.Group("/locations")
	{
		loc.POST("", handlers.CreateLocation)
		loc.GET("", handlers.GetLocations)
		loc.GET("/:id", handlers.GetLocationByID)
	}

	products := api.Group("/products")
	{
		products.POST("", handlers.CreateProduct)
		products.GET("", handlers.GetProducts)
	}

	inv := api.Group("/inventory")
	{
		inv.GET("", handlers.GetInventory)
		inv.GET("/expiring", handlers.GetExpiringSoon)
		inv.POST("", handlers.ReceiveStock)
	}

	txn := api.Group("/transactions")
	{
		txn.GET("", handlers.GetTransactions)
	}

}