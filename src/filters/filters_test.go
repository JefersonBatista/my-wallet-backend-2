package filters

import (
	"my-wallet-backend-2/src/models"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestTransactionsByDescription(t *testing.T) {
	transactions := []*models.Transaction{
		{Description: "Preciso de palavras com acento pra testar direito"},
		{Description: "Não me venha com essa"},
		{Description: "Maiúsculas e minúsculas não devem importar"},
		{Description: "Com essas descrições, não me resta problemas no teste"},
	}

	query := "NAOM"

	expected := []*models.Transaction{
		{Description: "Não me venha com essa"},
		{Description: "Com essas descrições, não me resta problemas no teste"},
	}

	result := TransactionsByDescription(transactions, query)

	if len(result) != len(expected) {
		t.Errorf("Expected %d transactions, but got %d", len(expected), len(result))
	}

	for i, transaction := range result {
		if transaction.Description != expected[i].Description {
			t.Errorf("Expected transaction description '%s', but got '%s'", expected[i].Description, transaction.Description)
		}
	}

	queryToEmpty := "sim"
	resultToEmpty := TransactionsByDescription(transactions, queryToEmpty)

	if resultToEmpty == nil {
		t.Error("Expected empty transaction list, but got nil")
		return
	}

	if len(resultToEmpty) != 0 {
		t.Errorf("Expected 0 transactions, but got %d", len(resultToEmpty))
	}
}

func TestTransactionsByDate(t *testing.T) {
	transactions := []*models.Transaction{
		{Timestamp: 10},
		{Timestamp: 15},
		{Timestamp: 30},
		{Timestamp: 40},
		{Timestamp: 60},
	}

	result := TransactionsByDate(transactions, 15, 40)
	resultWithoutStart := TransactionsByDate(transactions, -1, 40)
	resultWithoutEnd := TransactionsByDate(transactions, 15, -1)
	emptyResult := TransactionsByDate(transactions, 100, 200)

	expected := []*models.Transaction{
		{Timestamp: 15},
		{Timestamp: 30},
		{Timestamp: 40},
	}

	if len(result) != len(expected) {
		t.Errorf("Expected %d transactions, but got %d", len(expected), len(result))
	}

	for i, transaction := range result {
		if transaction.Timestamp != expected[i].Timestamp {
			t.Errorf("Expected transaction timestamp '%d', but got '%d'", expected[i].Timestamp, transaction.Timestamp)
		}
	}

	if len(resultWithoutStart) != 4 {
		t.Errorf("Expected 4 transactions, removing start, but got %d", len(resultWithoutStart))
	}

	if len(resultWithoutEnd) != 4 {
		t.Errorf("Expected 4 transactions, removing end, but got %d", len(resultWithoutEnd))
	}

	if emptyResult == nil {
		t.Error("Expected empty transaction list, but got nil")
		return
	}

	if len(emptyResult) != 0 {
		t.Errorf("Expected 0 transactions, but got %d", len(emptyResult))
	}
}

func TestObjectIDs(t *testing.T) {
	data := []*models.Transaction{
		{Description: "test1", Timestamp: 15},
		{Description: "test2", Timestamp: 30},
		{Description: "test3", Timestamp: 60},
		{Description: "false", Timestamp: 33},
	}

	transactions := make([]*models.Transaction, len(data))
	for i, transaction := range data {
		transactions[i] = transaction
		transaction.ID = bson.NewObjectID()
	}

	description := "test"
	end := 40

	expected := []bson.ObjectID{
		transactions[0].ID,
		transactions[1].ID,
	}

	result := ObjectIDs(transactions, description, -1, end)

	if len(result) != len(expected) {
		t.Errorf("Expected %d object IDs, but got %d", len(expected), len(result))
	}

	for i, id := range result {
		if id != expected[i] {
			t.Errorf("Expected object ID '%s', but got '%s'", expected[i].Hex(), id.Hex())
		}
	}

	descriptionToEmpty := "nonexistent"
	resultToEmpty := ObjectIDs(transactions, descriptionToEmpty, -1, -1)

	if resultToEmpty == nil {
		t.Error("Expected empty object ID list, but got nil")
		return
	}

	if len(resultToEmpty) != 0 {
		t.Errorf("Expected 0 object IDs, but got %d", len(resultToEmpty))
	}
}
