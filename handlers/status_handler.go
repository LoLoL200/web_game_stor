package handlers

import (
	"encoding/json"
	"net/http"
	"web_game_store/base"
)

func StatusHandler(write http.ResponseWriter, request *http.Request) {
	// Search by Sale
	for _, product := range base.Products {
		if product.Sale == true {
			//Marchal
			json.NewEncoder(write).Encode(product)
		}
	}

}
