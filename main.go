package main

import (
	"MineGame/api"
	"MineGame/enterprise"
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	enterprise := enterprise.NewEnterprise(ctx)
	handlers := api.NewHTTPHandlers(enterprise)
	server := api.NewHTTPServer(handlers)

	fmt.Println("The game started!")
	if err := server.Run(); err != nil {
		fmt.Println("failed to run a server:", err)
	}
}
