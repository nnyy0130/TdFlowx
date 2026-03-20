package service

import (
	"log"
	"sync"

	"github.com/injoyai/tdx"
)

var (
	tdxClient *tdx.Client
	clientOnce sync.Once
)

func GetTDXClient() *tdx.Client {
	clientOnce.Do(func() {
		var err error
		tdxClient, err = tdx.Dial("81.70.151.186:7709", tdx.WithRedial())
		if err != nil {
			log.Fatalf("Failed to connect to TDX: %v", err)
		}
		log.Println("Connected to TDX server (81.70.151.186:7709) successfully")
	})
	return tdxClient
}
