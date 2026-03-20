package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/injoyai/tdx/protocol"
	"gushiAPI/service"
)

type Quote struct {
	Symbol     string                 `json:"symbol"`
	Name       string                 `json:"name"`
	Region     string                 `json:"region"`
	LastPrice  float64                `json:"last_price"`
	PrevClose  float64                `json:"prev_close"`
	Open       float64                `json:"open"`
	High       float64                `json:"high"`
	Low        float64                `json:"low"`
	Volume     int64                  `json:"volume"`
	Amount     float64                `json:"amount"`
	Timestamp  int64                  `json:"timestamp"`
	Session    string                 `json:"session"`
	Ext        map[string]interface{} `json:"ext"`
}

func GetQuotes(c *gin.Context) {
	var symbols []string

	if symbolsStr := c.Query("symbols"); symbolsStr != "" {
		symbols = strings.Split(symbolsStr, ",")
	} else if universesStr := c.Query("universes"); universesStr != "" {
		c.JSON(http.StatusNotImplemented, gin.H{
			"error": "Universes not implemented yet",
		})
		return
	} else {
		var req struct {
			Symbols  []string `json:"symbols"`
			Universes []string `json:"universes"`
		}
		if err := c.ShouldBindJSON(&req); err == nil {
			if len(req.Symbols) > 0 {
				symbols = req.Symbols
			} else if len(req.Universes) > 0 {
				c.JSON(http.StatusNotImplemented, gin.H{
					"error": "Universes not implemented yet",
				})
				return
			}
		}
	}

	if len(symbols) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "symbols or universes required",
		})
		return
	}

	tdxCodes := make([]string, len(symbols))
	for i, s := range symbols {
		code, err := convertSymbolToTDX(s)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		tdxCodes[i] = code
	}

	client := service.GetTDXClient()
	quotes, err := client.GetQuote(tdxCodes...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	result := make([]Quote, len(quotes))
	for i, q := range quotes {
		result[i] = convertQuoteToAPI(q, symbols[i])
	}

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func convertQuoteToAPI(q *protocol.Quote, symbol string) Quote {
	changePct := 0.0
	if q.K.Last.Float64() > 0 && q.K.Close.Float64() > 0 {
		changePct = (q.K.Last.Float64() - q.K.Close.Float64()) / q.K.Close.Float64() * 100
	}

	ext := map[string]interface{}{
		"change_pct": changePct,
	}

	bidAsk := make([]map[string]interface{}, 5)
	for i := 0; i < 5; i++ {
		if i < len(q.BuyLevel) {
			bidAsk[i] = map[string]interface{}{
				"bid_price":  q.BuyLevel[i].Price.Float64(),
				"bid_volume": q.BuyLevel[i].Number,
			}
		}
		if i < len(q.SellLevel) {
			if bidAsk[i] == nil {
				bidAsk[i] = map[string]interface{}{}
			}
			bidAsk[i]["ask_price"] = q.SellLevel[i].Price.Float64()
			bidAsk[i]["ask_volume"] = q.SellLevel[i].Number
		}
	}
	ext["bid_ask"] = bidAsk

	return Quote{
		Symbol:    symbol,
		Name:      q.Code,
		Region:    "CN",
		LastPrice: q.K.Last.Float64(),
		PrevClose: q.K.Close.Float64(),
		Open:      q.K.Open.Float64(),
		High:      q.K.High.Float64(),
		Low:       q.K.Low.Float64(),
		Volume:    int64(q.TotalHand),
		Amount:    q.Amount,
		Timestamp: timestampMs(time.Now()),
		Session:   "trading",
		Ext:       ext,
	}
}
