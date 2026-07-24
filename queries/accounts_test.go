package queries

import (
	"context"
	"reflect"
	"testing"
	"time"

	"minibank/domain"
	"minibank/infra"
	"minibank/logger"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/mongo"
)

func TestAccountRepo_SaveAccount(t *testing.T) {
	log := logger.NewLogger(zerolog.InfoLevel)
	mongoConfig := domain.LoadMongoConfig()
	ctx := context.TODO()
	client, _ := infra.Connect(ctx, mongoConfig)
	repo := newAccountRepo(client)
	type fields struct {
		client *mongo.Client
	}
	type args struct {
		ctx     context.Context
		log     *zerolog.Logger
		account *domain.Account
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name:    "Normal case",
			args:    args{
				ctx:     ctx,
				log:     log,
				account: &domain.Account{
					AccountId:  uuid.NewString(),
					Balance:    10000,
					PinCode:    "1234",
					Status:     domain.Active,
					Type:       domain.Checking,
					CustomerId: uuid.NewString(),
					CreatedAt:  time.Now(),
					UpdatedAt:  time.Now(),
				},
			},
			wantErr: false,
		},


	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := repo.SaveAccount(tt.args.ctx, tt.args.log, 
				tt.args.account); (err != nil) != tt.wantErr {
				t.Errorf("AccountRepo.SaveAccount() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAccountRepo_FindAccountByID(t *testing.T) {
	type fields struct {
		client *mongo.Client
	}
	type args struct {
		ctx       context.Context
		log       *zerolog.Logger
		accountID string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *domain.Account
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &AccountRepo{
				client: tt.fields.client,
			}
			got, err := a.FindAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("AccountRepo.FindAccountByID() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AccountRepo.FindAccountByID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountRepo_DeleteAccountByID(t *testing.T) {
	type fields struct {
		client *mongo.Client
	}
	type args struct {
		ctx       context.Context
		log       *zerolog.Logger
		accountID string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &AccountRepo{
				client: tt.fields.client,
			}
			if err := a.DeleteAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID); (err != nil) != tt.wantErr {
				t.Errorf("AccountRepo.DeleteAccountByID() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
