package handlers

import (
	"github.com/gin-gonic/gin"
	"backend/internals/database"
	"backend/internals/models"
	"backend/pkg/response"
)

type CreateProductInput struct {
	SkuCode 	string 	`json: "sku_code" binding:"required"`
	Category 	string 	`json: "category"`
	ShelfLife 	uint 	`json: "shelflife"`
	MinThreshold uint 	`json: "min_threshold"`
	Hazardous 	bool 	`json: "hazardous"`
}

func CreateProduct(c *gin.Context) {
	var in CreateProductInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, 400, "invalid input ", err.Error())
		return
	}

	product := models.Product{
		SkuCode: in.SkuCode,
		Category: in.Category,
		Shelflife: in.ShelfLife,
		MinThreshold: in.MinThreshold,
		Hazardous: in.Hazardous,
		IsActive: true,
	}

	if err := database.DB.Create(&product).Error; err != nil {
		response.Error(c, 500, "failed to create product", err.Error())
		return
	}

	response.Success(c, 201, "product created", product)
}

func GetProducts(c *gin.Context) {
	var products []models.Product

	if err := database.DB.Find(&products).Error; err != nil {
		response.Error(c, 500, "failed to fetch products", err.Error())
		return
	}

	response.Success(c, 200, "products fetched", products)
}