package main

import (
   	"fmt"
	"github.com/sumedh210/URL-Shortner/internal/config"
)

func main(){
	cfg := config.Load()
	fmt.Println("🔧 Configuration Loaded:")
	fmt.Printf("  Server Port: %s\n", cfg.ServerPort)
	fmt.Printf("  Database: %s@%s:%d/%s\n", 
		cfg.DBUser, cfg.DBHost, cfg.DBPort, cfg.DBName)
	fmt.Printf("  Redis: %s:%d\n", cfg.RedisHost, cfg.RedisPort)
	fmt.Printf("  Base URL: %s\n", cfg.BaseURL)
	fmt.Printf("  Environment: %s\n", cfg.Environment)
}