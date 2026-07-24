package queries

import "go.mongodb.org/mongo-driver/mongo"

type TransactionRepo struct {
	client *mongo.Client
}

func newTransactionRepo(client *mongo.Client) *TransactionRepo {
	return &TransactionRepo{client: client}
}
