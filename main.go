package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type Application struct {
	PORT   string
	DB_URL string
}

type ResponseData struct {
	ApplicationPort string `json:"port"`   // The `json:"port"` tag ensures the JSON key is "port"
	DatabaseURL     string `json:"db_url"` // The `json:"db_url"` tag ensures the JSON key is "db_url"
}

func (a *Application) homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello from a simple Go server!")

	data := ResponseData{
		ApplicationPort: a.PORT,
		DatabaseURL:     a.DB_URL,
	}
	jsonBytes, err := json.Marshal(data)
    if err != nil {
		fmt.Errorf("not able to convert the data")
	}
	w.Write(jsonBytes)

}

func main() {
	err := godotenv.Load("./secret/.env")
	if err != nil {
		fmt.Errorf("Unable to load .env file")
	}
	PORT := os.Getenv("PORT")
	DB_URL := os.Getenv("DATABASE_URL")

	app := &Application{
		PORT:   PORT,
		DB_URL: DB_URL,
	}

	http.HandleFunc("/", app.homeHandler)

	PORT = fmt.Sprintf(":%s", PORT)

	fmt.Print("Started at ", PORT)

	err = http.ListenAndServe(PORT, nil)
	if err != nil {
		log.Fatal(err) // log.Fatal exits the program if the server fails
	}
}
