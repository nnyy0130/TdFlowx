package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Universe struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var universes = []Universe{
	{ID: "CN_Equity_A", Name: "A股", Description: "沪深A股"},
	{ID: "CN_ETF", Name: "ETF", Description: "沪深ETF"},
}

func GetUniverses(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": universes,
	})
}
