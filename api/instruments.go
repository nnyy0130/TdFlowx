package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gushiAPI/service"
)

type Instrument struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Exchange string `json:"exchange"`
	Region   string `json:"region"`
}

func GetInstruments(c *gin.Context) {
	var symbols []string

	if symbolsStr := c.Query("symbols"); symbolsStr != "" {
		symbols = strings.Split(symbolsStr, ",")
	} else {
		var req struct {
			Symbols []string `json:"symbols"`
		}
		if err := c.ShouldBindJSON(&req); err == nil && len(req.Symbols) > 0 {
			symbols = req.Symbols
		}
	}

	if len(symbols) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "symbols required",
		})
		return
	}

	client := service.GetTDXClient()
	instruments := make([]Instrument, 0, len(symbols))

	for _, symbol := range symbols {
		tdxCode, err := convertSymbolToTDX(symbol)
		if err != nil {
			continue
		}

		quotes, err := client.GetQuote(tdxCode)
		if err == nil && len(quotes) > 0 {
			parts := strings.Split(symbol, ".")
			instruments = append(instruments, Instrument{
				Symbol:   symbol,
				Name:     quotes[0].Code,
				Type:     "stock",
				Exchange: parts[1],
				Region:   "CN",
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": instruments,
	})
}
