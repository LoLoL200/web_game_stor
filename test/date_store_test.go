package test

import (
	"testing"
	"web_game_store/base"
)

func TestDataStore(t *testing.T) {
	basejson := base.Products
	for _, product := range basejson {
		if !product.Sale {
			t.Errorf("Product '%s' (ID: %d) is expected to be on sale, but Sale is %v",
				product.Name, product.ID, product.Sale)
			return
		}

	}

}
