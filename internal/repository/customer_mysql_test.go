package repository_test

import (
	"app/internal"
	"app/internal/repository"
	"app/internal/repository/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQueriesRepoMysql_GetTotalCondition(t *testing.T) {
	db, err := test.SetupTestDB()
	assert.NoError(t, err)
	defer db.Close()
	t.Run("should return Totals By Condition", func(t *testing.T) {
		// Arrange
		db := test.GetDB()
		defer db.Close()

		queriesRepo := repository.NewCustomersMySQL(db)
		expectedTotals := []internal.TotalByConditionResponse{
			{Condition: 1, TotalRounded: 3000},
			{Condition: 0, TotalRounded: 4200},
		}

		// Act
		totals, err := queriesRepo.GetTotalByCondition()

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, totals)
		assert.NotEmpty(t, totals)
		assert.Equal(t, expectedTotals, totals)
	})
}

func TestQueriesRepoMysql_TopFiveCustomers(t *testing.T) {
	db, err := test.SetupTestDB()
	assert.NoError(t, err)
	defer db.Close()
	t.Run("deve retornar o top 5 clientes", func(t *testing.T) {
		// Arrange
		db := test.GetDB()
		defer db.Close()

		queriesRepo := repository.NewCustomersMySQL(db)
		expectedCustomers := []internal.CustomerTopSpentResponse{
			{Id: 7, FirstName: "Eve", LastName: "Johnson", TotalSpent: 1400},
			{Id: 5, FirstName: "Charlie", LastName: "Brown", TotalSpent: 1000},
			{Id: 2, FirstName: "Jane", LastName: "Doe", TotalSpent: 400},
			{Id: 1, FirstName: "John", LastName: "Doe", TotalSpent: 200},
		}

		// Act
		customers, err := queriesRepo.GetTopFiveActiveCustomers()

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, customers)
		assert.NotEmpty(t, customers)
		assert.Equal(t, expectedCustomers, customers)
	})
}
