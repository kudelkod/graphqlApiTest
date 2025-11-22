package main

import (
	"fmt"
	"grphqlApi/internal/api"
	"grphqlApi/internal/config"
	"grphqlApi/internal/service"
	"grphqlApi/internal/writer"
	"log"
	"os"
)

func main() {
	cfg := config.NewConfig()
	fmt.Println(cfg)
	apiProvider := api.NewBesellerAPI(cfg)
	fileWriter := writer.NewFileWriter()
	ymlService := service.NewYMLService(cfg, apiProvider, fileWriter)

	if err := ymlService.GenerateYML(); err != nil {
		log.Fatalf("Error generating YML: %v", err)
		os.Exit(1)
	}

	log.Println(fmt.Sprintf("YML file generated successfully: %s", cfg.FileName))
}
