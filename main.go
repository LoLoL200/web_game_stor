package main

import (
	"fmt"
	"net/http"
	"web_game_store/handlers"
)

// link http
var itemHandler = handlers.ItemHandler
var listHandler = handlers.ListHandler
var statusHandler = handlers.StatusHandler
var addHandler = handlers.AddHandler

func main() {
	//Http link
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/item", itemHandler)
	http.HandleFunc("/list", listHandler)
	http.HandleFunc("/status", statusHandler)
	fmt.Print("Localhost kisten on http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}
