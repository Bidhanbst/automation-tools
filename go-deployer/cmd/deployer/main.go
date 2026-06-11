package main

import (
	"deploymentTool/internal/config"
	"deploymentTool/internal/pipeline"
	"log"
)

func main() {
	cfg, err := config.Load("deploy.yaml")
	if err != nil {
		log.Fatal(err)
	}
	if err := pipeline.Run(cfg); err != nil {
		log.Fatal("deployment failed:", err)
	}
	log.Println("deployment successful")
}
