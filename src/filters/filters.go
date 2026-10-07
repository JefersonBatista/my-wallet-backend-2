package filters

import (
	"my-wallet-backend-2/src/models"
	"strings"
	"unicode"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/text/unicode/norm"
)

func TransactionsByDescription(transactions []*models.Transaction, query string) []*models.Transaction {
	normalizeText := func(text string) string {
		var normalized strings.Builder

		for _, r := range norm.NFD.String(text) {
			if !unicode.Is(unicode.Mn, r) && unicode.IsLetter(r) {
				normalized.WriteRune(unicode.ToLower(r))
			}
		}

		return normalized.String()
	}

	normQuery := normalizeText(query)

	filtered := []*models.Transaction{}
	for _, transaction := range transactions {
		normDescription := normalizeText(transaction.Description)

		if strings.Contains(string(normDescription), string(normQuery)) {
			filtered = append(filtered, transaction)
		}
	}

	return filtered
}

func TransactionsByDate(transactions []*models.Transaction, start, end int) []*models.Transaction {
	filtered := []*models.Transaction{}

	for _, transaction := range transactions {
		if (start < 0 || transaction.Timestamp >= uint(start)) && (end < 0 || transaction.Timestamp <= uint(end)) {
			filtered = append(filtered, transaction)
		}
	}

	return filtered
}

func ObjectIDs(transactions []*models.Transaction, query string, start, end int) []bson.ObjectID {
	filtered := TransactionsByDescription(transactions, query)
	filtered = TransactionsByDate(filtered, start, end)

	result := make([]bson.ObjectID, len(filtered))
	for i, transaction := range filtered {
		result[i] = transaction.ID
	}

	return result
}
