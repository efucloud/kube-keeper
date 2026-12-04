package inital

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/efucloud/common"
	"github.com/efucloud/kube-keeper/pkg/config"
	"github.com/efucloud/kube-keeper/pkg/models/daos"
	"github.com/efucloud/kube-keeper/pkg/utils"
	"gorm.io/gorm"
)

// InitializeAdminAccount creates the configured local administrator when OIDC
// is disabled. An existing account keeps its password unless it is empty.
func InitializeAdminAccount() {
	if config.ApplicationConfig.OidcConfig.Enable {
		return
	}
	if err := initializeAdminAccount(config.DBConnect, config.ApplicationConfig.AdminAccount); err != nil {
		config.Logger.Fatalf("initialize admin account failed: %s", err.Error())
	}
}

func initializeAdminAccount(db *gorm.DB, accountConfig config.AdminAccount) error {
	if db == nil {
		return errors.New("database connection is not initialized")
	}
	accountConfig.Default()
	if accountConfig.Username == "" {
		return errors.New("adminAccount.username is required when OIDC is disabled")
	}

	var account daos.Account
	err := db.Where("username = ? AND del_flag = ?", accountConfig.Username, "active").First(&account).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("get admin account by username %q: %w", accountConfig.Username, err)
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if accountConfig.Password == "" {
			return errors.New("adminAccount.password is required when the admin account does not exist")
		}
		passwordHash, hashErr := common.GeneratePassword(accountConfig.Password, config.PasswordSalt)
		if hashErr != nil {
			return fmt.Errorf("hash admin password: %w", hashErr)
		}
		account = daos.Account{
			ID:        utils.GenerateDatabaseId(),
			CreatorId: "system",
			UpdaterId: "system",
			Username:  accountConfig.Username,
			Nickname:  accountConfig.Nickname,
			Role:      config.SystemRoleAdmin,
			Enable:    true,
			Email:     accountConfig.Email,
			Phone:     accountConfig.Phone,
			Language:  "zh",
			Password:  passwordHash,
		}
		if createErr := db.Create(&account).Error; createErr != nil {
			return fmt.Errorf("create admin account %q: %w", accountConfig.Username, createErr)
		}
		invalidateAdminAccountCache(account)
		if config.Logger != nil {
			config.Logger.Infof("created local admin account: %s", accountConfig.Username)
		}
		return nil
	}

	if account.Password != "" {
		if config.Logger != nil {
			config.Logger.Infof("local admin account already exists: %s", accountConfig.Username)
		}
		return nil
	}
	if accountConfig.Password == "" {
		return errors.New("adminAccount.password is required when the existing admin account has no password")
	}

	passwordHash, hashErr := common.GeneratePassword(accountConfig.Password, config.PasswordSalt)
	if hashErr != nil {
		return fmt.Errorf("hash admin password: %w", hashErr)
	}
	updates := map[string]interface{}{
		"password":   passwordHash,
		"role":       config.SystemRoleAdmin,
		"enable":     true,
		"updater_id": "system",
		"updated_at": time.Now(),
	}
	if updateErr := db.Model(&account).Updates(updates).Error; updateErr != nil {
		return fmt.Errorf("initialize password for admin account %q: %w", accountConfig.Username, updateErr)
	}
	invalidateAdminAccountCache(account)
	if config.Logger != nil {
		config.Logger.Infof("initialized password for existing admin account: %s", accountConfig.Username)
	}
	return nil
}

func invalidateAdminAccountCache(account daos.Account) {
	if config.RedisClient == nil {
		return
	}
	keys := []string{
		config.CacheKey("cache", "account", "id", account.ID),
		config.CacheKey("cache", "account", "username", strings.ToLower(account.Username)),
	}
	if err := config.RedisClient.Del(context.Background(), keys...).Err(); err != nil && config.Logger != nil {
		config.Logger.Warnf("invalidate admin account cache failed: %s", err.Error())
	}
}
