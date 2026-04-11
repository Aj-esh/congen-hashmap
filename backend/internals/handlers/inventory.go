package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"backend/internals/database"
	"backend/internals/models"
	"backend/pkg/response"
)

type RecieveStockInput struct {
	pid 		uint 		`json: "pid" binding:"required"`
	locid 		uint 		`json: "locid" binding:"required"`
	batchNo 	string 		`json: "batch_no" binding:"required"`
	quantity 	uint 		`json: "quantity" binding:"required"`
	mfgDate 	time.Time 	`json: "manufacture_date" binding:"required"`
	expiryDate 	time.Time 	`json: "expiry_date" binding:"required"`
	userID 	uint 		`json: "user_id" binding:"required"`
	referenceID string 		`json: "reference_id"`
}

func ReceiveStock(c *gin.Context) {
	var in RecieveStockInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, 400, "invalid input ", err.Error())
		return
	}

	err := database.DB.Transaction(
		func(tx *gorm.DB) error {
			var inv models.Inventory

			result := tx.Where(
				"pid = ? AND locid = ? AND batchn = ? AND expiry = ?",
				in.pid, in.locid, in.batchNo, in.expiryDate,
			).First(&inv)

			if result.Error == gorm.ErrRecordNotFound {
				inv = models.Inventory{
					PID: in.pid,
					LocID: in.locid,
					BatchNo: in.batchNo,
					Quantity: in.quantity,
					MfgDate: in.mfgDate,
					ExpiryDate: in.expiryDate,
				}

				if err := tx.Create(&inv).Error; err != nil {
					return err
				}
			} else if result.Error == nil {
				return result.Error
			} else {
				if err := tx.Model(&models.Inventory{}).
					Where("id = ?", inv.ID).
					Update("quantity", gorm.Expr("quantity + ?", in.quantity)).Error; err != nil {
					return err
				}
			}

			txn := models.Transaction{
				Ttype:	"INBOUND",
				PID: in.pid,
				LocID: in.locid,
				BatchNo: in.batchNo,
				Qchange: in.quantity,
				ReferenceID: in.referenceID,
				UserID: in.userID,
			}
			if err := tx.Create(&txn).Error; err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			response.Error(c, 500, "failed to receive stock", err.Error())
			return
		}

		response.Success(c, 200, "stock received successfully", nil)
}

func GetInventory(c *gin.Context) {
	var inventory []models.Inventory
	pid, locid := c.Query("pid"), c.Query("locid")

	q := database.DB.Preload("Product").Preload("Location")
	if pid != "" {
		q = q.Where("pid = ?", pid)
	}
	if locid != "" {
		q = q.Where("locid = ?", locid)
	}

	if err := q.Find(&inventory).Error; err != nil {
		response.Error(c, 500, "failed to fetch inventory", err.Error())
		return
	}

	response.Success(c, 200, "inventory fetched", inventory)
} 

func GetExpiringSoon(c *gin.Context) {
	days := c.DefaultQuery("days", "7")
	var inventory []models.Inventory

	if err := database.DB.
		Preload("Product").
		Where("expiry <= NOW() + INTERVAL '? days'", days).
		Where("quantity > 0").
		Order("expiry ASC").
		Find(&inventory).Error; err != nil {
		response.Error(c, 500, "failed to fetch expiring inventory", err.Error())
		return
	}

	response.Success(c, 200, "expiring inventory fetched", inventory)
}