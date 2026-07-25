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

var (
	accountIDGen  = uuid.NewString()
	customerIDGen = uuid.NewString()
	BalanceGen    = 1000
	PinCodeGen    = "1234"
	StatusGen     = domain.Active
	TypeGen       = domain.Savings
	createdAtGen  = time.Now().UTC().Truncate(time.Millisecond)
	updatedAtGen  = time.Now().UTC().Truncate(time.Millisecond)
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
			name: "Normal case",
			args: args{
				ctx: ctx,
				log: log,
				account: &domain.Account{
					AccountId:  accountIDGen,
					Balance:    BalanceGen,
					PinCode:    PinCodeGen,
					Status:     StatusGen,
					Type:       TypeGen,
					CustomerId: customerIDGen,
					CreatedAt:  createdAtGen,
					UpdatedAt:  updatedAtGen,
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
	log := logger.NewLogger(zerolog.InfoLevel)
	mongoConfig := domain.LoadMongoConfig()
	ctx := context.TODO()
	client, _ := infra.Connect(ctx, mongoConfig)
	repo := newAccountRepo(client)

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
		args    args
		want    *domain.Account
		wantErr bool
	}{
		{
			name: "Finding case",
			args: args{
				ctx:       ctx,
				log:       log,
				accountID: accountIDGen,
			},
			want: &domain.Account{
				AccountId:  accountIDGen,
				Balance:    BalanceGen,
				PinCode:    PinCodeGen,
				Status:     StatusGen,
				Type:       TypeGen,
				CustomerId: customerIDGen,
				CreatedAt:  createdAtGen,
				UpdatedAt:  updatedAtGen,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.SaveAccount(ctx, log, tt.want)
			if err != nil {
				t.Errorf("Failed to save account err: %v", err)
			}
			t.Cleanup(func() {
				_ = repo.DeleteAccountByID(
					tt.args.ctx,
					tt.args.log,
					tt.args.accountID,
				)
			})

			got, err := repo.FindAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("AccountRepo.FindAccountByID() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AccountRepo.FindAccountByID() = %v, want %v", got, tt.want)
			}
			t.Logf("Successful for finding account by id: %v", got.AccountId)
		})
	}
}

func TestAccountRepo_DeleteAccountByID(t *testing.T) {
	log := logger.NewLogger(zerolog.InfoLevel)
	mongoConfig := domain.LoadMongoConfig()
	ctx := context.TODO()
	client, _ := infra.Connect(ctx, mongoConfig)
	repo := newAccountRepo(client)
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
		args    args
		account *domain.Account
		wantErr bool
	}{{
		name: "Deletion case",
		args: args{
			ctx:       ctx,
			log:       log,
			accountID: accountIDGen,
		},
		wantErr: false,
		account: &domain.Account{
			AccountId:  accountIDGen,
			Balance:    BalanceGen,
			PinCode:    PinCodeGen,
			Status:     StatusGen,
			Type:       TypeGen,
			CustomerId: customerIDGen,
			CreatedAt:  createdAtGen,
			UpdatedAt:  updatedAtGen,
		},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.SaveAccount(ctx, log, tt.account)
			if err != nil {
				t.Errorf("Failed to save account err: %v", err)
			}
			if err := repo.DeleteAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID); (err != nil) != tt.wantErr {
				t.Errorf("AccountRepo.DeleteAccountByID() error = %v, wantErr %v", err, tt.wantErr)
			}
			t.Logf("Successful for deleting account by id: %v", tt.args.accountID)
		})
	}
}
