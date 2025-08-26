package main

import (
	"log"
	"net/http"

	"oracle-object-finder/internal/web"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Overload()

	http.HandleFunc("/", web.IndexHandler)
	http.HandleFunc("/export", web.ExportHandler)

	log.Println("UI запущен на http://localhost:8080  (пароли берутся из .env)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
