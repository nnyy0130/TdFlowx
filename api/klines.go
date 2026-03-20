package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/injoyai/tdx/protocol"
	"gushiAPI/service"
)

type CompactKlineData struct {
	Timestamp []int64   `json:"timestamp"`
	Open      []float64 `json:"open"`
	High      []float64 `json:"high"`
	Low       []float64 `json:"low"`
	Close     []float64 `json:"close"`
	Volume    []int64   `json:"volume"`
	Amount    []float64 `json:"amount"`
}

var periodMapping = map[string]uint8{
	"1m":  protocol.TypeKlineMinute,
	"5m":  protocol.TypeKline5Minute,
	"15m": protocol.TypeKline15Minute,
	"30m": protocol.TypeKline30Minute,
	"60m": protocol.TypeKline60Minute,
	"4h":  protocol.TypeKline60Minute,
	"1d":  protocol.TypeKlineDay,
	"1w":  protocol.TypeKlineWeek,
	"1M":  protocol.TypeKlineMonth,
	"1Q":  protocol.TypeKlineQuarter,
	"1Y":  protocol.TypeKlineYear,
}

func GetKlines(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "symbol required",
		})
		return
	}

	period := c.DefaultQuery("period", "1d")
	countStr := c.DefaultQuery("count", "100")

	count, err := strconv.Atoi(countStr)
	if err != nil || count <= 0 {
		count = 100
	}
	if count > 10000 {
		count = 10000
	}

	tdxCode, err := convertSymbolToTDX(symbol)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	klineType, ok := periodMapping[period]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid period",
		})
		return
	}

	client := service.GetTDXClient()

	var klines []*protocol.Kline
	start := uint16(0)
	remaining := count

	for remaining > 0 {
		fetchCount := uint16(min(remaining, 800))
		var resp *protocol.KlineResp
		var err error

		switch klineType {
		case protocol.TypeKlineMinute:
			resp, err = client.GetKlineMinute(tdxCode, start, fetchCount)
		case protocol.TypeKline5Minute:
			resp, err = client.GetKline5Minute(tdxCode, start, fetchCount)
		case protocol.TypeKline15Minute:
			resp, err = client.GetKline15Minute(tdxCode, start, fetchCount)
		case protocol.TypeKline30Minute:
			resp, err = client.GetKline30Minute(tdxCode, start, fetchCount)
		case protocol.TypeKline60Minute:
			resp, err = client.GetKline60Minute(tdxCode, start, fetchCount)
		case protocol.TypeKlineDay:
			resp, err = client.GetKlineDay(tdxCode, start, fetchCount)
		case protocol.TypeKlineWeek:
			resp, err = client.GetKlineWeek(tdxCode, start, fetchCount)
		case protocol.TypeKlineMonth:
			resp, err = client.GetKlineMonth(tdxCode, start, fetchCount)
		case protocol.TypeKlineQuarter:
			resp, err = client.GetKlineQuarter(tdxCode, start, fetchCount)
		case protocol.TypeKlineYear:
			resp, err = client.GetKlineYear(tdxCode, start, fetchCount)
		default:
			resp, err = client.GetKlineDay(tdxCode, start, fetchCount)
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		if len(resp.List) == 0 {
			break
		}

		klines = append(klines, resp.List...)
		remaining -= len(resp.List)
		start += uint16(len(resp.List))

		if len(resp.List) < int(fetchCount) {
			break
		}
	}

	if len(klines) > count {
		klines = klines[len(klines)-count:]
	}

	data := convertKlinesToAPI(klines)

	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}

func GetKlinesIntraday(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "symbol required",
		})
		return
	}

	period := c.DefaultQuery("period", "1m")
	countStr := c.Query("count")

	tdxCode, err := convertSymbolToTDX(symbol)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	klineType, ok := periodMapping[period]
	if !ok {
		klineType = protocol.TypeKlineMinute
	}

	client := service.GetTDXClient()

	var resp *protocol.KlineResp
	switch klineType {
	case protocol.TypeKline5Minute:
		resp, err = client.GetKline5Minute(tdxCode, 0, 800)
	case protocol.TypeKline15Minute:
		resp, err = client.GetKline15Minute(tdxCode, 0, 800)
	case protocol.TypeKline30Minute:
		resp, err = client.GetKline30Minute(tdxCode, 0, 800)
	case protocol.TypeKline60Minute:
		resp, err = client.GetKline60Minute(tdxCode, 0, 800)
	default:
		resp, err = client.GetKlineMinute(tdxCode, 0, 800)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	klines := resp.List
	if countStr != "" {
		count, err := strconv.Atoi(countStr)
		if err == nil && count > 0 && count < len(klines) {
			klines = klines[len(klines)-count:]
		}
	}

	data := convertKlinesToAPI(klines)

	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}

func convertKlinesToAPI(klines []*protocol.Kline) CompactKlineData {
	data := CompactKlineData{
		Timestamp: make([]int64, len(klines)),
		Open:      make([]float64, len(klines)),
		High:      make([]float64, len(klines)),
		Low:       make([]float64, len(klines)),
		Close:     make([]float64, len(klines)),
		Volume:    make([]int64, len(klines)),
		Amount:    make([]float64, len(klines)),
	}

	for i, k := range klines {
		data.Timestamp[i] = timestampMs(k.Time)
		data.Open[i] = k.Open.Float64()
		data.High[i] = k.High.Float64()
		data.Low[i] = k.Low.Float64()
		data.Close[i] = k.Close.Float64()
		data.Volume[i] = k.Volume
		data.Amount[i] = k.Amount.Float64()
	}

	return data
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
