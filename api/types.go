package api

import (
	"fmt"
	"strings"
	"time"
)

func convertSymbolToTDX(symbol string) (string, error) {
	parts := strings.Split(symbol, ".")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid symbol format: %s", symbol)
	}

	code := parts[0]
	market := strings.ToUpper(parts[1])

	switch market {
	case "SH":
		return "sh" + code, nil
	case "SZ":
		return "sz" + code, nil
	case "BJ":
		return "bj" + code, nil
	default:
		return "", fmt.Errorf("unsupported market: %s", market)
	}
}

func convertTDXSymbolToStandard(tdxSymbol string) string {
	if strings.HasPrefix(tdxSymbol, "sh") {
		return tdxSymbol[2:] + ".SH"
	} else if strings.HasPrefix(tdxSymbol, "sz") {
		return tdxSymbol[2:] + ".SZ"
	} else if strings.HasPrefix(tdxSymbol, "bj") {
		return tdxSymbol[2:] + ".BJ"
	}
	return tdxSymbol
}

func timestampMs(t time.Time) int64 {
	return t.UnixMilli()
}
