package services

import (
	"context"
	"net/http"
	"testing"

	"github.com/efucloud/common"
	"github.com/efucloud/kube-keeper/pkg/config"
	"github.com/efucloud/kube-keeper/pkg/models/daos"
	"github.com/efucloud/kube-keeper/pkg/models/dtos"
	"github.com/glebarez/sqlite"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestLoginByPassword(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err = db.AutoMigrate(&daos.Account{}); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	originalConfig := config.ApplicationConfig
	originalDB := config.DBConnect
	originalRedis := config.RedisClient
	originalLogger := config.Logger
	defer func() {
		config.ApplicationConfig = originalConfig
		config.DBConnect = originalDB
		config.RedisClient = originalRedis
		config.Logger = originalLogger
	}()

	config.ApplicationConfig = &config.Config{
		OidcConfig: config.OidcConfig{Enable: false},
		TokenConfig: config.TokenConfig{
			Issuer:        "password-login-test",
			ExpireSeconds: 3600,
		},
	}
	config.DBConnect = db
	config.RedisClient = nil
	config.Logger = zap.NewNop().Sugar()
	if err = config.LoadSystemTokenKeys(); err != nil {
		t.Fatalf("load system token keys: %v", err)
	}

	passwordHash, err := common.GeneratePassword("correct-password", config.PasswordSalt)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	account := daos.Account{
		ID:        "local-admin",
		CreatorId: "system",
		UpdaterId: "system",
		Username:  "admin",
		Nickname:  "系统管理员",
		Role:      config.SystemRoleAdmin,
		Enable:    true,
		Email:     "admin@example.test",
		Phone:     "13900000002",
		Language:  "zh",
		Password:  passwordHash,
	}
	if err = db.Create(&account).Error; err != nil {
		t.Fatalf("create account: %v", err)
	}

	svc := OAuthService{}
	response, errorData := svc.LoginByPassword(context.Background(), dtos.LoginByPassword{
		Username: "admin",
		Password: "correct-password",
	})
	if errorData.IsNotNil() {
		t.Fatalf("login with password: %v", errorData.Err)
	}
	if response.AccessToken == "" {
		t.Fatal("expected access token")
	}

	_, errorData = svc.LoginByPassword(context.Background(), dtos.LoginByPassword{
		Username: "admin",
		Password: "wrong-password",
	})
	if !errorData.IsNotNil() || errorData.ResponseCode != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized for a wrong password, got %+v", errorData)
	}

	_, errorData = svc.LoginByOIDC(context.Background(), dtos.LoginByOIDC{Code: "unused"})
	if !errorData.IsNotNil() || errorData.ResponseCode != http.StatusForbidden {
		t.Fatalf("expected OIDC login to be disabled, got %+v", errorData)
	}

	config.ApplicationConfig.OidcConfig.Enable = true
	_, errorData = svc.LoginByPassword(context.Background(), dtos.LoginByPassword{
		Username: "admin",
		Password: "correct-password",
	})
	if !errorData.IsNotNil() || errorData.ResponseCode != http.StatusForbidden {
		t.Fatalf("expected password login to be disabled for OIDC, got %+v", errorData)
	}
}
