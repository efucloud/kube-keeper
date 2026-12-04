package inital

import (
	"testing"

	"github.com/efucloud/common"
	"github.com/efucloud/kube-keeper/pkg/config"
	"github.com/efucloud/kube-keeper/pkg/models/daos"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestInitializeAdminAccountCreatesPasswordHashOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err = db.AutoMigrate(&daos.Account{}); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	accountConfig := config.AdminAccount{
		Username: "admin",
		Password: "first-password",
		Nickname: "系统管理员",
		Email:    "admin@example.test",
		Phone:    "13900000000",
	}
	if err = initializeAdminAccount(db, accountConfig); err != nil {
		t.Fatalf("initialize admin account: %v", err)
	}

	var account daos.Account
	if err = db.Where("username = ?", accountConfig.Username).First(&account).Error; err != nil {
		t.Fatalf("get admin account: %v", err)
	}
	if account.Role != config.SystemRoleAdmin || !account.Enable {
		t.Fatalf("unexpected admin state: role=%q enable=%v", account.Role, account.Enable)
	}
	if account.Password == accountConfig.Password {
		t.Fatal("password must not be stored as plain text")
	}
	if err = common.ComparePassword(account.Password, accountConfig.Password, config.PasswordSalt); err != nil {
		t.Fatalf("stored password hash does not match configured password: %v", err)
	}

	firstPasswordHash := account.Password
	accountConfig.Password = "second-password"
	if err = initializeAdminAccount(db, accountConfig); err != nil {
		t.Fatalf("initialize existing admin account: %v", err)
	}
	if err = db.Where("username = ?", accountConfig.Username).First(&account).Error; err != nil {
		t.Fatalf("get existing admin account: %v", err)
	}
	if account.Password != firstPasswordHash {
		t.Fatal("existing non-empty admin password must not be overwritten")
	}
}

func TestInitializeAdminAccountFillsMissingPassword(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err = db.AutoMigrate(&daos.Account{}); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	existing := daos.Account{
		ID:        "existing-admin",
		CreatorId: "system",
		UpdaterId: "system",
		Username:  "admin",
		Nickname:  "管理员",
		Role:      "none",
		Enable:    false,
		Email:     "existing@example.test",
		Phone:     "13900000001",
		Language:  "zh",
	}
	if err = db.Create(&existing).Error; err != nil {
		t.Fatalf("create existing account: %v", err)
	}

	accountConfig := config.AdminAccount{
		Username: "admin",
		Password: "bootstrap-password",
	}
	if err = initializeAdminAccount(db, accountConfig); err != nil {
		t.Fatalf("initialize existing passwordless admin: %v", err)
	}

	var account daos.Account
	if err = db.Where("username = ?", accountConfig.Username).First(&account).Error; err != nil {
		t.Fatalf("get admin account: %v", err)
	}
	if !account.Enable || account.Role != config.SystemRoleAdmin {
		t.Fatalf("passwordless admin was not promoted: role=%q enable=%v", account.Role, account.Enable)
	}
	if err = common.ComparePassword(account.Password, accountConfig.Password, config.PasswordSalt); err != nil {
		t.Fatalf("bootstrap password hash does not match: %v", err)
	}
}
