package main

import (
	"fmt"
	"freelance_market/config"
	"freelance_market/router"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Setup router
	r := router.SetupRouter()

	addr := ":" + cfg.Port

	fmt.Printf("%s running in %s mode at http://localhost%s\n", cfg.Name, cfg.Env, addr)

	// r.Run(port)
	if err := r.Run(addr); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
