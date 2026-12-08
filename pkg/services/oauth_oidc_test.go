package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/efucloud/kube-keeper/pkg/config"
	"github.com/efucloud/kube-keeper/pkg/models/dtos"
	"go.uber.org/zap"
)

func TestLoginByOIDCRequiresInitializedProvider(t *testing.T) {
	restoreOIDCTestConfig(t, nil)

	svc := OAuthService{}
	_, errorData := svc.LoginByOIDC(context.Background(), dtos.LoginByOIDC{Code: "test-code"})

	if !errorData.IsNotNil() {
		t.Fatal("expected an error when the OIDC provider is not initialized")
	}
	if errorData.ResponseCode != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %+v", http.StatusInternalServerError, errorData)
	}
}

func TestLoginByOIDCHandlesUserInfoFailure(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if err := request.ParseForm(); err != nil {
			t.Errorf("parse token request form: %v", err)
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"access_token":"test-access-token","token_type":"Bearer"}`))
	}))
	defer tokenServer.Close()

	userInfoServer := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if authorization := request.Header.Get("Authorization"); authorization != "Bearer test-access-token" {
			t.Errorf("expected bearer token, got %q", authorization)
		}
		http.Error(response, "invalid token", http.StatusUnauthorized)
	}))
	defer userInfoServer.Close()

	provider := (&oidc.ProviderConfig{
		IssuerURL:   "https://issuer.example.test",
		AuthURL:     "https://issuer.example.test/oauth/authorize",
		TokenURL:    tokenServer.URL,
		UserInfoURL: userInfoServer.URL,
	}).NewProvider(context.Background())
	restoreOIDCTestConfig(t, provider)

	svc := OAuthService{}
	_, errorData := svc.LoginByOIDC(context.Background(), dtos.LoginByOIDC{
		Code:        "test-code",
		RedirectUri: "https://keeper.example.test/oauth/callback",
	})

	if !errorData.IsNotNil() {
		t.Fatal("expected an error when the UserInfo request fails")
	}
	if errorData.ResponseCode != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %+v", http.StatusInternalServerError, errorData)
	}
}

func restoreOIDCTestConfig(t *testing.T, provider *oidc.Provider) {
	t.Helper()

	originalConfig := config.ApplicationConfig
	originalProvider := config.AuthProvider
	originalLogger := config.Logger
	t.Cleanup(func() {
		config.ApplicationConfig = originalConfig
		config.AuthProvider = originalProvider
		config.Logger = originalLogger
	})

	config.ApplicationConfig = &config.Config{
		OidcConfig: config.OidcConfig{
			Enable:       true,
			ClientId:     "test-client",
			ClientSecret: "test-secret",
		},
	}
	config.AuthProvider = provider
	config.Logger = zap.NewNop().Sugar()
}
