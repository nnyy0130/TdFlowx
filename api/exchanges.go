package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Exchange struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

var exchanges = []Exchange{
	{ID: "SH", Name: "上海证券交易所", Region: "CN"},
	{ID: "SZ", Name: "深圳证券交易所", Region: "CN"},
	{ID: "BJ", Name: "北京证券交易所", Region: "CN"},
}

func GetExchanges(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": exchanges,
	})
}
