package handlers

import (
	"github.com/gin-gonic/gin"
	"backend/internals/database"
	"backend/internals/models"
	"backend/pkg/response"
)

func GetTransactions(c *gin.Context) {
	var transactions []models.Transaction

	pid, locid, txType := c.Query("pid"), c.Query("locid"), c.Query("type")
	q := database.DB

	if pid != "" {
		q = q.Where("pid = ?", pid)
	}
	if locid != "" {
		q = q.Where("locid = ?", locid)
	}
	if txType != "" {
		q = q.Where("type = ?", txType)
	}

	if err := q.Order("CreatedAt DESC").
		Find(&transactions).Error; err != nil {
		response.Error(c, 500, "failed to fetch transactions", err.Error())
		return
	}

	response.Success(c, 200, "transactions fetched", transactions)
}