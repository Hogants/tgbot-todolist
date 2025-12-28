package main

import (
	"tgbot-todolist/config"
	"tgbot-todolist/grpc"
)

func main() {
	cfg := config.LoadConfig()
	application := grpc.New(cfg.Port)
	application.MustRun()
}
