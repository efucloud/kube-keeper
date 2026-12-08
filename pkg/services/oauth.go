package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/efucloud/common"
	"github.com/efucloud/kube-keeper/pkg/config"
	dtos2 "github.com/efucloud/kube-keeper/pkg/models/dtos"
	"golang.org/x/oauth2"
)

type OAuthService struct {
}

func (svc *OAuthService) Userinfo(ctx context.Context, userId string) (userinfo dtos2.AuthedUserInfo, errorData common.ErrorData) {
	accSvc := AccountService{}
	var acc dtos2.AccountDetail
	acc, errorData = accSvc.GetAccountByID(ctx, userId)
	data, _ := json.Marshal(acc)
	_ = json.Unmarshal(data, &userinfo)
	return
}

func (svc *OAuthService) LoginByOIDC(ctx context.Context, loginParam dtos2.LoginByOIDC) (response dtos2.AccessTokenResponse, errorData common.ErrorData) {
	if !config.ApplicationConfig.OidcConfig.Enable {
		errorData.Err = errors.New("OIDC authentication is disabled")
		errorData.MsgCode = config.MsgCodeOidcLoginDisabled
		errorData.ResponseCode = http.StatusForbidden
		return
	}
	var (
		token    *oauth2.Token
		userInfo *oidc.UserInfo
		account  dtos2.AccountDetail
	)
	if config.AuthProvider == nil {
		errorData.Err = errors.New("OIDC provider is not initialized")
		errorData.ResponseCode = http.StatusInternalServerError
		config.Logger.Error(errorData.Err)
		return
	}
	oauthCfg := &oauth2.Config{
		ClientID:     config.ApplicationConfig.OidcConfig.ClientId,
		ClientSecret: config.ApplicationConfig.OidcConfig.ClientSecret,
		Endpoint:     config.AuthProvider.Endpoint(),
		RedirectURL:  loginParam.RedirectUri,
	}
	token, errorData.Err = oauthCfg.Exchange(ctx, loginParam.Code)
	if errorData.IsNotNil() {
		config.Logger.Errorf("exchange OIDC authorization code: %v", errorData.Err)
		errorData.ResponseCode = http.StatusInternalServerError
		return
	}
	if token == nil || token.AccessToken == "" {
		errorData.Err = errors.New("OIDC token exchange returned an empty access token")
		errorData.ResponseCode = http.StatusInternalServerError
		config.Logger.Error(errorData.Err)
		return
	}

	userInfo, errorData.Err = config.AuthProvider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{
		AccessToken: token.AccessToken,
		TokenType:   "Bearer", // The UserInfo endpoint requires a bearer token as per RFC6750
	}))
	if errorData.IsNotNil() {
		config.Logger.Errorf("get OIDC user info: %v", errorData.Err)
		errorData.ResponseCode = http.StatusInternalServerError
		return
	}
	if userInfo == nil {
		errorData.Err = errors.New("OIDC user info response is empty")
		errorData.ResponseCode = http.StatusInternalServerError
		config.Logger.Error(errorData.Err)
		return
	}

	var (
		create dtos2.AccountCreate
	)
	accSvc := AccountService{}
	errorData.Err = userInfo.Claims(&create)
	if errorData.IsNotNil() {
		config.Logger.Error(errorData.Err)
		return
	}
	create.Role = "none"
	if common.StringInArray(create.Email, config.ApplicationConfig.OidcConfig.AdminEmails) {
		create.Role = "admin"
	}
	_, errorData = accSvc.CreateOrUpdateAccount(ctx, create)
	if errorData.IsNotNil() {
		config.Logger.Error(errorData.Err)
		return
	}
	account, errorData = accSvc.GetAccountByID(ctx, create.ID)
	if errorData.IsNotNil() {
		config.Logger.Error(errorData.Err)
		return
	}
	if !account.Enable {
		errorData.Err = errors.New("account is disabled")
		errorData.MsgCode = config.MsgCodeUsernameOrPasswordNotRight
		errorData.ResponseCode = http.StatusUnauthorized
		return
	}
	tokenSvc := SystemTokenService{}
	response, errorData = tokenSvc.IssueAccessToken(ctx, account)
	return
}

func (svc *OAuthService) LoginByPassword(ctx context.Context, loginParam dtos2.LoginByPassword) (response dtos2.AccessTokenResponse, errorData common.ErrorData) {
	if config.ApplicationConfig.OidcConfig.Enable {
		errorData.Err = errors.New("OIDC authentication is enabled")
		errorData.MsgCode = config.MsgCodePasswordLoginDisabled
		errorData.ResponseCode = http.StatusForbidden
		return
	}

	invalidCredentials := func() (dtos2.AccessTokenResponse, common.ErrorData) {
		errorData.Err = errors.New("username or password is not right")
		errorData.MsgCode = config.MsgCodeUsernameOrPasswordNotRight
		errorData.ResponseCode = http.StatusUnauthorized
		return response, errorData
	}

	accSvc := AccountService{}
	account, getErrorData := accSvc.GetAccountByUsername(ctx, loginParam.Username)
	if getErrorData.IsNotNil() || account.ID == "" || !account.Enable {
		return invalidCredentials()
	}
	passwordHash, getErrorData := accSvc.GetAccountPasswordByID(ctx, account.ID)
	if getErrorData.IsNotNil() || passwordHash == "" {
		return invalidCredentials()
	}
	if err := common.ComparePassword(passwordHash, loginParam.Password, config.PasswordSalt); err != nil {
		return invalidCredentials()
	}

	tokenSvc := SystemTokenService{}
	return tokenSvc.IssueAccessToken(ctx, account)
}
