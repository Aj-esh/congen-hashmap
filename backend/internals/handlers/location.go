package handlers

import (
	"github.com/gin-gonic/gin"
	"backend/internals/database"
	"backend/internals/models"
	"backend/pkg/response"
)

type CreateLocationInput struct {
	WarehouseID uint 	`json: "warehouse_id" binding:"required"`
	Warecode 	string 	`json: "warecode" binding:"required"`
	Floor 		uint 	`json: "floor" binding:"required"`
	Quater 		uint 	`json: "quater" binding:"required"`
	Aisle 		uint 	`json: "aisle" binding:"required"`
	Shelf 		uint 	`json: "shelf" binding:"required"`
	Rack 		uint 	`json: "rack" binding:"required"`
	Active 		bool 	`json: "is_active"` 
}

func CreateLocation(c *gin.Context) {
	var in CreateLocationInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, 400, "invalid input ", err.Error())
		return
	}

	loc := models.Locations{
		WarehouseID: in.WarehouseID,
		Warecode: in.Warecode,
		Floor: in.Floor,
		Quater: in.Quater,
		Aisle: in.Aisle,
		Shelf: in.Shelf,
		Rack: in.Rack,
		IsActive: in.Active,
	}

	if err := database.DB.Create(&loc).Error; err != nil {
		response.Error(c, 500, "failed to create location", err.Error())
		return
	}

	response.Success(c, 201, "location created", loc)
}

func GetLocations(c *gin.Context) {
	var locs []models.Locations
	warehouseID := c.Query("warehouse_id")

	q := database.DB
	if warehouseID != "" {
		q = q.Where("warehouse_id = ?", warehouseID)
	}

	if err := q.Find(&locs).Error; err != nil {
		response.Error(c, 500, "failed to fetch locations", err.Error())
		return
	}

	response.Success(c, 200, "locations fetched", locs)
}

func GetLocationByID(c *gin.Context) {
	id := c.Param("id")
	var loc models.Locations

	if err:= database.DB.First(&loc, id).Error; err != nil {
		response.Error(c, 404, "location not found", err.Error())
		return
	}

	response.Success(c, 200, "location fetched", loc)
}