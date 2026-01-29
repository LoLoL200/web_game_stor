package handlers

import (
	"encoding/json"
	"net/http"
	"web_game_store/base"
)

func AddHandler(write http.ResponseWriter, request *http.Request) {
	var product base.Product

	//
	err := json.NewDecoder(request.Body).Decode(&product)
	if err != nil {
		http.Error(write, "invalid json", http.StatusBadRequest)
		return
	}
	defer request.Body.Close()

	//
	product.ID = len(base.Products) + 1
	base.Products = append(base.Products, product)

	//
	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusCreated)
	json.NewEncoder(write).Encode(product)

}
