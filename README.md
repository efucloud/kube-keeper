# kube-keeper

[中文说明](./README.zh-CN.md)

`kube-keeper` is a Kubernetes cluster management platform for multi-cluster access, RBAC, terminal access, and AI-assisted operations.

## Overview

This repository contains:

- A Go backend service
- Kubernetes deployment manifests for `kube-keeper`, MySQL, and Redis

## Deployment

Deployment manifests are available in:

- [docs/mysql.yaml](/Users/cloudy/Documents/efucloud/kube-keeper/docs/mysql.yaml)
- [docs/redis.yaml](/Users/cloudy/Documents/efucloud/kube-keeper/docs/redis.yaml)
- [docs/kube-keeper.yaml](/Users/cloudy/Documents/efucloud/kube-keeper/docs/kube-keeper.yaml)

These manifests currently:

- do not include `Namespace` resources
- do not include `Ingress`
- deploy MySQL and Redis as standalone dependencies

### Images

The manifests use these images:

- `ghcr.io/efucloud/kube-keeper:latest`
- `registry.cn-shenzhen.aliyuncs.com/efucloud-public/mysql:9.5.0`
- `registry.cn-shenzhen.aliyuncs.com/efucloud-public/redis:7.2-alpine`

### Apply manifests

Update the values in [docs/kube-keeper.yaml](/Users/cloudy/Documents/efucloud/kube-keeper/docs/kube-keeper.yaml) before deployment, especially:

- `oidcConfig.clientId`
- `oidcConfig.clientSecret`
- `oidcConfig.issuer`
- `oidcConfig.enable`
- `oidcConfig.adminEmails`
- `adminAccount.username`
- `adminAccount.password`
- `tokenConfig.issuer`
- `tokenConfig.expireSeconds`
- `chatConfig.address`
- `chatConfig.apiKey`
- `chatConfig.model`

Then deploy in order:

```bash
kubectl apply -f docs/mysql.yaml
kubectl apply -f docs/redis.yaml
kubectl apply -f docs/kube-keeper.yaml
```

The service listens on port `9002` inside the cluster.

## OIDC Authentication

The `oidcConfig.enable` setting selects the authentication mode:

- `enable: true`: the frontend redirects to OIDC, and emails listed in `oidcConfig.adminEmails` become administrators when their accounts are created.
- `enable: false`: local username/password login is enabled. At startup, `adminAccount` is created when missing. If an existing administrator has no password, the configured password is initialized once; an existing non-empty password is never overwritten.

Example:

```yaml
oidcConfig:
  enable: false
  issuer: https://eauth.efucloud.com
  clientId: your-client-id
  clientSecret: your-client-secret
  adminEmails:
    - admin@efucloud.com
adminAccount:
  username: admin
  password: change-me
  nickname: System Administrator
  email: admin@efucloud.com
  phone: "13988888888"
```

Local passwords are bcrypt hashes stored in `account.password` and are never returned by the user APIs.

System access tokens are signed with an embedded RSA key pair under `pkg/embeds/token`.

You can use [efucloud/eauth](https://github.com/efucloud/eauth) as the OIDC authentication provider for `kube-keeper`.

For `eauth` deployment and OIDC provider setup details, see:

- [efucloud/eauth](https://github.com/efucloud/eauth)

After you prepare the OIDC client in `eauth`, copy the following values into [deploy/kube-keeper.yaml](/Users/cloudy/Documents/efucloud/kube-keeper/deploy/kube-keeper.yaml):

- `issuer`
- `clientId`
- `clientSecret`
- `enable: true`

## License

This project is licensed under the GNU Affero General Public License v3.0. See [LICENSE](/Users/cloudy/Documents/efucloud/kube-keeper/LICENSE).

## Notes

- The current Kubernetes manifests use MySQL `root` to initialize and migrate tables automatically.
- Redis is configured in standalone mode.
