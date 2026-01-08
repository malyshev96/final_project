package server

import (
	"final_project/pkg/api"
	"log"
	"net/http"
)

func StartServer(port string) {
	api.Init()
	http.Handle("/", http.FileServer(http.Dir("./web")))
	log.Printf("Запуск сервера. Порт:%s", port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Ошибка запуска сервера", err)
	}
}
