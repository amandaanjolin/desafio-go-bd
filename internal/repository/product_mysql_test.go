package repository_test

import (
	"app/internal"
	"app/internal/repository"
	"app/internal/repository/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQueriesRepoMysql_Top5Products(t *testing.T) {
	db, err := test.SetupTestDB()
	assert.NoError(t, err)
	defer db.Close()
	t.Run("should return Top 5 Products", func(t *testing.T) {
		// Arrange
		db := test.GetDB()
		defer db.Close()

		queriesRepo := repository.NewProductsMySQL(db)
		expectedProducts := []internal.ProductTopSoldResponse{
			{Id: 4, Description: "Product 4", TotalQuantitySold: 800},
			{Id: 3, Description: "Product 3", TotalQuantitySold: 452},
			{Id: 6, Description: "Product 6", TotalQuantitySold: 280},
			{Id: 1, Description: "Product 1", TotalQuantitySold: 200},
			{Id: 2, Description: "Product 2", TotalQuantitySold: 200},
		}

		// Act
		products, err := queriesRepo.GetTopFiveProducts()

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, products)
		assert.NotEmpty(t, products)
		assert.Equal(t, expectedProducts, products)
	})
}
