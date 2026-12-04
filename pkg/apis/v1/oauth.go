package v1

import (
	"context"
	"encoding/json"
	"errors"
	filters2 "github.com/efucloud/kube-keeper/pkg/apis/filters"
	config2 "github.com/efucloud/kube-keeper/pkg/config"
	"github.com/efucloud/kube-keeper/pkg/models/dtos"
	"github.com/efucloud/kube-keeper/pkg/services"
	"net/http"
	"strings"

	"github.com/efucloud/common"
	"github.com/efucloud/kube-keeper/pkg/utils"
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	restful "github.com/emicklei/go-restful/v3"
)

type OAuthResource struct {
	Svc services.OAuthService
}

func (r OAuthResource) AddWebService(ws *restful.WebService) {
	apiInfo := common.ApiInfo{}
	apiInfo.Tag = "oauth"
	apiInfo.Description = "OAuth"
	apiExtend := ""
	common.RegisterApiInfo(apiInfo)
	ws.Route(ws.GET(config2.APIPrefix+apiExtend+"/userinfo").
		Doc("获取用户信息").
		Notes("获取用户信息").
		Param(ws.HeaderParameter(config2.AuthHeader, "请求Token").Required(true)).
		To(r.userinfo).
		Returns(http.StatusOK, "请求成功", dtos.AuthedUserInfo{}).
		Returns(http.StatusBadRequest, "请求数据无法处理", dtos.ResponseError{}).
		Returns(http.StatusInternalServerError, "内部处理逻辑错误", dtos.ResponseError{}).
		Filter(filters2.ClientInfo).Filter(filters2.I18n).Filter(filters2.Log).Filter(filters2.Auth).
		Metadata(restfulspec.KeyOpenAPITags, apiInfo.Tags()).
		Metadata(config2.FrontApiTag, "getUserinfo"))
	ws.Route(ws.GET(config2.APIPrefix+apiExtend+"/oauth-info").
		Doc("获取认证地址").
		Notes("获取认证地址").
		To(r.oauthInfo).
		Returns(http.StatusOK, "请求成功", dtos.OidcConfig{}).
		Returns(http.StatusBadRequest, "请求数据无法处理", dtos.ResponseError{}).
		Returns(http.StatusInternalServerError, "内部处理逻辑错误", dtos.ResponseError{}).
		Filter(filters2.ClientInfo).Filter(filters2.I18n).Filter(filters2.Log).
		Metadata(restfulspec.KeyOpenAPITags, apiInfo.Tags()).
		Metadata(config2.FrontApiTag, "getAuthorizeInfo"))
	ws.Route(ws.POST(config2.APIPrefix+apiExtend+"/oauth/oidc").
		Doc("OIDC方式登录").
		Notes("仅在oidcConfig.enable为true时可用。OIDC回调后前端给到后端的Code接口，用于换取第三方身份信息并签发系统Token").
		To(r.loginByOIDC).
		Reads(dtos.LoginByOIDC{}).
		Returns(http.StatusOK, "成功", dtos.AccessTokenResponse{}).
		Returns(http.StatusBadRequest, "请求数据无法处理", dtos.ResponseError{}).
		Returns(http.StatusForbidden, "OIDC认证未开启", dtos.ResponseError{}).
		Returns(http.StatusInternalServerError, "内部处理逻辑错误", dtos.ResponseError{}).
		Filter(filters2.ClientInfo).Filter(filters2.I18n).Filter(filters2.Log).
		Metadata(restfulspec.KeyOpenAPITags, apiInfo.Tags()).
		Metadata(config2.FrontApiTag, "loginByOidc"))
	ws.Route(ws.POST(config2.APIPrefix+apiExtend+"/oauth/password").
		Doc("用户名密码登录").
		Notes("仅在oidcConfig.enable为false时可用，支持用户名、手机号码、邮箱或工号加密码登录").
		To(r.loginByPassword).
		Reads(dtos.LoginByPassword{}).
		Returns(http.StatusOK, "成功", dtos.AccessTokenResponse{}).
		Returns(http.StatusBadRequest, "请求数据无法处理", dtos.ResponseError{}).
		Returns(http.StatusUnauthorized, "用户名或密码错误", dtos.ResponseError{}).
		Returns(http.StatusForbidden, "密码认证未开启", dtos.ResponseError{}).
		Returns(http.StatusInternalServerError, "内部处理逻辑错误", dtos.ResponseError{}).
		Filter(filters2.ClientInfo).Filter(filters2.I18n).Filter(filters2.Log).
		Metadata(restfulspec.KeyOpenAPITags, apiInfo.Tags()).
		Metadata(config2.FrontApiTag, "loginByPassword"))
}

func (r OAuthResource) loginByOIDC(req *restful.Request, resp *restful.Response) {
	lang := common.GetLanguageFromReq(req, config2.RequestLanguage)
	var (
		errorData  common.ErrorData
		result     dtos.AccessTokenResponse
		loginParam dtos.LoginByOIDC
	)
	ctx := context.Background()
	if reqCtx := req.Attribute(config2.RequestContext); reqCtx != nil {
		ctx = reqCtx.(context.Context)
	}
	ctx = context.WithValue(ctx, config2.ContextRequestLanguage, lang)
	errorData.Err = json.NewDecoder(req.Request.Body).Decode(&loginParam)
	if errorData.IsNotNil() {
		config2.Logger.Error(errorData.Err)
		errorData.MsgCode = config2.MsgCodeJsonDecodeFailed
		errorData.ResponseCode = http.StatusBadRequest
		errorData.Lang = lang
		common.ResponseErrorMessage(ctx, req, resp, config2.Bundle, errorData)
		return
	}
	result, errorData = r.Svc.LoginByOIDC(ctx, loginParam)
	if errorData.IsNotNil() {
		config2.Logger.Error(errorData.Err)
		errorData.Lang = lang
		common.ResponseErrorMessage(ctx, req, resp, config2.Bundle, errorData)
		return
	}
	common.ResponseSuccess(resp, result)
}

func (r OAuthResource) loginByPassword(req *restful.Request, resp *restful.Response) {
	lang := common.GetLanguageFromReq(req, config2.RequestLanguage)
	var (
		errorData  common.ErrorData
		result     dtos.AccessTokenResponse
		loginParam dtos.LoginByPassword
	)
	ctx := context.Background()
	if reqCtx := req.Attribute(config2.RequestContext); reqCtx != nil {
		ctx = reqCtx.(context.Context)
	}
	ctx = context.WithValue(ctx, config2.ContextRequestLanguage, lang)
	errorData.Err = json.NewDecoder(req.Request.Body).Decode(&loginParam)
	if errorData.IsNotNil() {
		errorData.MsgCode = config2.MsgCodeJsonDecodeFailed
		errorData.ResponseCode = http.StatusBadRequest
		errorData.Lang = lang
		common.ResponseErrorMessage(ctx, req, resp, config2.Bundle, errorData)
		return
	}
	loginParam.Username = strings.TrimSpace(loginParam.Username)
	if loginParam.Username == "" || loginParam.Password == "" {
		errorData.Err = errors.New("username and password are required")
		errorData.MsgCode = config2.MsgCodeRequestDataInvalid
		errorData.ResponseCode = http.StatusBadRequest
		errorData.Lang = lang
		common.ResponseErrorMessage(ctx, req, resp, config2.Bundle, errorData)
		return
	}

	result, errorData = r.Svc.LoginByPassword(ctx, loginParam)
	if errorData.IsNotNil() {
		errorData.Lang = lang
		common.ResponseErrorMessage(ctx, req, resp, config2.Bundle, errorData)
		return
	}
	common.ResponseSuccess(resp, result)
}

func (r OAuthResource) oauthInfo(req *restful.Request, resp *restful.Response) {
	info := dtos.OidcConfig{Enable: config2.ApplicationConfig.OidcConfig.Enable}
	if info.Enable {
		info.Issuer = config2.ApplicationConfig.OidcConfig.Issuer
		info.ClientId = config2.ApplicationConfig.OidcConfig.ClientId
	}
	common.ResponseSuccess(resp, info)
}

func (r OAuthResource) userinfo(req *restful.Request, resp *restful.Response) {
	lang := common.GetLanguageFromReq(req, config2.RequestLanguage)
	var (
		errorData common.ErrorData
		userinfo  dtos.AuthedUserInfo
	)
	ctx := context.Background()
	if reqCtx := req.Attribute(config2.RequestContext); reqCtx != nil {
		ctx = reqCtx.(context.Context)
	}
	ctx = context.WithValue(ctx, config2.ContextRequestLanguage, lang)
	userId := req.Attribute(string(config2.RequestUserId))
	if userId == nil {
		errorData.MsgCode = config2.MsgCodeUserInfoIsEmpty
		errorData.Lang = lang
		common.ResponseErrorMessage(ctx, req, resp, config2.Bundle, errorData)
		return
	}
	userinfo, errorData = r.Svc.Userinfo(ctx, userId.(string))
	if errorData.IsNotNil() {
		config2.Logger.Error(errorData.Err)
		errorData.Lang = lang
		common.ResponseErrorMessage(ctx, req, resp, config2.Bundle, errorData)
		return
	}
	userinfo.RemoteAddress = utils.GetRemoteAddress(req.Request.RemoteAddr)
	common.ResponseSuccess(resp, userinfo)
}
