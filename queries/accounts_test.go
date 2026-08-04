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
	BalanceGen    = 1000
	PinCodeGen    = "1234"
	StatusGen     = domain.Active
	TypeGen       = domain.Savings
	createdAtGen  = time.Now().UTC().Truncate(time.Millisecond)
	updatedAtGen  = time.Now().UTC().Truncate(time.Millisecond)
)

func TestAccountRepo_SaveAccount(t *testing.T) {
	log := logger.NewLogger(zerolog.InfoLevel)

	envLoader := domain.GetEnvLoader().Load(log)
	mongoConfig := envLoader.LoadMongoConfig()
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
					AccountId:  "",
					Balance:    BalanceGen,
					PinCode:    PinCodeGen,
					Status:     StatusGen,
					Type:       TypeGen,
					CustomerId: "",
					CreatedAt:  createdAtGen,
					UpdatedAt:  updatedAtGen,
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountIDGen := uuid.NewString()
			customerIDGen := uuid.NewString()
			tt.args.account.AccountId = accountIDGen
			tt.args.account.CustomerId = customerIDGen

			if err := repo.SaveAccount(tt.args.ctx, tt.args.log,
				tt.args.account); (err != nil) != tt.wantErr {
				t.Errorf("AccountRepo.SaveAccount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				t.Cleanup(func() {
					_ = repo.DeleteAccountByID(tt.args.ctx, tt.args.log, accountIDGen)
				})
			}
		})
	}
}

func TestAccountRepo_FindAccountByID(t *testing.T) {
	log := logger.NewLogger(zerolog.InfoLevel)

	envLoader := domain.GetEnvLoader().Load(log)
	mongoConfig := envLoader.LoadMongoConfig()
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
				accountID: "",
			},
			want: &domain.Account{
				AccountId:  "",
				Balance:    BalanceGen,
				PinCode:    PinCodeGen,
				Status:     StatusGen,
				Type:       TypeGen,
				CustomerId: "",
				CreatedAt:  createdAtGen,
				UpdatedAt:  updatedAtGen,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountIDGen := uuid.NewString()
			customerIDGen := uuid.NewString()
			tt.args.accountID = accountIDGen
			tt.want.AccountId = accountIDGen
			tt.want.CustomerId = customerIDGen

			err := repo.SaveAccount(ctx, log, tt.want)
			if err != nil {
				t.Errorf("Failed to save account err: %v", err)
				return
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
	
	envLoader := domain.GetEnvLoader().Load(log)
	mongoConfig := envLoader.LoadMongoConfig()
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
			accountID: "",
		},
		wantErr: false,
		account: &domain.Account{
			AccountId:  "",
			Balance:    BalanceGen,
			PinCode:    PinCodeGen,
			Status:     StatusGen,
			Type:       TypeGen,
			CustomerId: "",
			CreatedAt:  createdAtGen,
			UpdatedAt:  updatedAtGen,
		},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountIDGen := uuid.NewString()
			customerIDGen := uuid.NewString()
			tt.args.accountID = accountIDGen
			tt.account.AccountId = accountIDGen
			tt.account.CustomerId = customerIDGen

			err := repo.SaveAccount(ctx, log, tt.account)
			if err != nil {
				t.Errorf("Failed to save account err: %v", err)
				return
			}
			t.Cleanup(func() {
				_ = repo.DeleteAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID)
			})
			if err := repo.DeleteAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID); (err != nil) != tt.wantErr {
				t.Errorf("AccountRepo.DeleteAccountByID() error = %v, wantErr %v", err, tt.wantErr)
			}
			t.Logf("Successful for deleting account by id: %v", tt.args.accountID)
		})
	}
}

func TestAccountRepo_UpdateAccountByID(t *testing.T) {
	log := logger.NewLogger(zerolog.InfoLevel)

	envLoader := domain.GetEnvLoader().Load(log)
	mongoConfig := envLoader.LoadMongoConfig()
	ctx := context.TODO()
	client, _ := infra.Connect(ctx, mongoConfig)
	repo := newAccountRepo(client)
	type args struct {
		ctx       context.Context
		log       *zerolog.Logger
		accountID string
		account   *domain.Account
	}
	tests := []struct {
		name    string
		args    args
		want    *domain.Account
		wantErr bool
	}{
		{
			name: "Updating case",
			args: args{
				ctx:       ctx,
				log:       log,
				accountID: "",
				account: &domain.Account{
					Balance:   2000,
					PinCode:   "5678",
					Status:    domain.Frozen,
					Type:      domain.Checking,
					UpdatedAt: time.Now().UTC().Truncate(time.Millisecond),
				},
			},
			want: &domain.Account{
				AccountId:  "",
				Balance:    2000,
				PinCode:    "5678",
				Status:     domain.Frozen,
				Type:       domain.Checking,
				CustomerId: "",
				CreatedAt:  createdAtGen,
				UpdatedAt:  time.Now().UTC().Truncate(time.Millisecond),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountIDGen := uuid.NewString()
			customerIDGen := uuid.NewString()
			tt.args.accountID = accountIDGen
			tt.want.AccountId = accountIDGen
			tt.want.CustomerId = customerIDGen
			tt.want.UpdatedAt = tt.args.account.UpdatedAt

			account := &domain.Account{
				AccountId:  accountIDGen,
				Balance:    BalanceGen,
				PinCode:    PinCodeGen,
				Status:     StatusGen,
				Type:       TypeGen,
				CustomerId: customerIDGen,
				CreatedAt:  createdAtGen,
				UpdatedAt:  updatedAtGen,
			}

			err := repo.SaveAccount(ctx, log, account)
			if err != nil {
				t.Errorf("Failed to save account err: %v", err)
				return
			}
			t.Cleanup(func() {
				_ = repo.DeleteAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID)
			})

			if err := repo.UpdateAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID, tt.args.account); (err != nil) != tt.wantErr {
				t.Fatalf("AccountRepo.UpdateAccountByID() error = %v, wantErr %v", err, tt.wantErr)
			}

			got, err := repo.FindAccountByID(tt.args.ctx, tt.args.log, tt.args.accountID)
			if err != nil {
				t.Fatalf("Failed to find updated account err: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AccountRepo.UpdateAccountByID() = %v, want %v", got, tt.want)
			}
			t.Logf("Successful for updating account by id: %v", got.AccountId)
		})
	}
}
