package main

import (
	"log"

	"mes/api"
	"mes/biz"
	"mes/codesys"
	"mes/config"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.LoadDefault()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("open db failed: %v", err)
	}

	svc := codesys.NewCodeService(db)

	if err := svc.AutoMigrate(); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	registry := biz.NewRegistry(svc)

	if err := registry.EnsureDefaults(nil); err != nil {
		log.Fatalf("ensure defaults failed: %v", err)
	}

	handler := api.NewHandler(svc, registry)

	r := gin.Default()
	handler.RegisterRoutes(r)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
