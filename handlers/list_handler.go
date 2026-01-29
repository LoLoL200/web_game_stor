package handlers

import (
	"encoding/json"
	"net/http"
	"web_game_store/base"
)

func ListHandler(write http.ResponseWriter, request *http.Request) {
	products := base.Products
	//
	json.NewEncoder(write).Encode(products)
}
