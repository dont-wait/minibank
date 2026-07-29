package queries

import (
	"context"

	"minibank/domain"

	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AccountRepo struct {
	client *mongo.Client
}

func newAccountRepo(client *mongo.Client) *AccountRepo {
	return &AccountRepo{client: client}
}

func (a *AccountRepo) SaveAccount(ctx context.Context, log *zerolog.Logger,
	account *domain.Account,
) error {
	log.Info().Msg("Starting saving account to db")
	accountColl := a.client.Database(domain.MinibankDBName).
		Collection(domain.AccountCollName)
	_, err := accountColl.InsertOne(ctx, account)
	if err != nil {
		log.Err(err).Msgf("Error while insert account document to %s collection", domain.AccountCollName)
	}
	log.Info().Msg("Completed saving account to db")

	return nil
}

func (a *AccountRepo) FindAccountByID(ctx context.Context, log *zerolog.Logger,
	accountID string,
) (*domain.Account, error) {
	log.Info().Msgf("Starting finding account by id: %s", accountID)
	accountColl := a.client.Database(domain.MinibankDBName).
		Collection(domain.AccountCollName)
	filter := bson.D{{Key: "account_id", Value: accountID}}
	var result domain.Account
	err := accountColl.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Info().Msgf("No document account found by id: %s", accountID)
			log.Err(err)
		}
	}
	log.Info().Msg("Completed finding account in db")

	return &result, nil
}

func (a *AccountRepo) UpdateAccountByID(ctx context.Context, log *zerolog.Logger, accountId string, account *domain.Account) error {
	log.Info().Msg("Starting update account to db")
	accountColl := a.client.Database(domain.MinibankDBName).
		Collection(domain.AccountCollName)

	// accountWantToUpdate :=  


	filter := bson.D{{
		Key: "account_id", 
		Value: accountId, }}

	update := bson.M{
		"$set": bson.M{
			"balance":    account.Balance,
			"pin_code":   account.PinCode,
			"status":     account.Status,
			"type":       account.Type,
			"updated_at": account.UpdatedAt,
		},
	}

	result, err := accountColl.UpdateOne(ctx, filter, update)
	if err != nil {
		log.Err(err).Msgf("Error while update account document to %s collection", domain.AccountCollName)
	}
	log.Info().Msgf("Documents matched: %v\n", result.MatchedCount)
	log.Info().Msgf("Documents updated: %v\n", result.ModifiedCount)
	log.Info().Msg("Completed updating account to db")

	return nil
}

func (a *AccountRepo) DeleteAccountByID(ctx context.Context, log *zerolog.Logger,
	accountID string,
) error {
	log.Info().Msgf("Starting deleting account by id: %s", accountID)
	coll := a.client.Database(domain.MinibankDBName).Collection(domain.AccountCollName)
	filter := bson.D{{Key: "account_id", Value: accountID}}
	result, err := coll.DeleteOne(ctx, filter)
	if err != nil {
		panic(err)
	}
	// Prints the number of deleted documents
	log.Info().Msgf("Documents deleted: %d\n", result.DeletedCount)
	return nil
}
