package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gushiAPI/api"
)

var validAPIKeys = map[string]bool{}

func init() {
	if keys := os.Getenv("TDX_API_KEYS"); keys != "" {
		for _, key := range strings.Split(keys, ",") {
			validAPIKeys[strings.TrimSpace(key)] = true
		}
	}
	if len(validAPIKeys) == 0 {
		validAPIKeys["demo-key"] = true
		log.Println("Warning: Using default demo API key. Set TDX_API_KEYS environment variable for production.")
	}
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("x-api-key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}
		
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "API key required",
			})
			c.Abort()
			return
		}

		if !validAPIKeys[apiKey] {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "TDX API Server",
			"version": "1.0.0",
		})
	})

	r.GET("/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	v1 := r.Group("/v1")
	v1.Use(authMiddleware())
	{
		v1.GET("/quotes", api.GetQuotes)
		v1.POST("/quotes", api.GetQuotes)
		
		v1.GET("/klines", api.GetKlines)
		v1.GET("/klines/intraday", api.GetKlinesIntraday)
		
		v1.GET("/instruments", api.GetInstruments)
		v1.POST("/instruments", api.GetInstruments)
		
		v1.GET("/exchanges", api.GetExchanges)
		
		v1.GET("/universes", api.GetUniverses)
	}

	log.Println("Starting TDX API server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
