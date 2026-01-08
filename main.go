package main

import (
	"final_project/pkg/db"
	"final_project/pkg/server"
)

const (
	DefaultPort = "7540"
	DBFile      = "scheduler.db"
)

func main() {
	db.Init(DBFile)
	server.StartServer(DefaultPort)
}
