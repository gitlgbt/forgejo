// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package admin

import (
	"net/http"

	system_model "forgejo.org/models/system"
	"forgejo.org/modules/base"
	"forgejo.org/modules/json"
	"forgejo.org/modules/setting"
	"forgejo.org/modules/setting/config"
	"forgejo.org/modules/web"
	"forgejo.org/services/context"
	"forgejo.org/services/forms"
)

const tplAuthNotice base.TplName = "admin/gitlgbt_auth_notice"

type authNotice struct {
	key   string
	title string
	flag  string
	value func() *config.Value[string]
}

var (
	signupNotice = authNotice{"gitlgbt.signup_notice", "auth_notice.tab_signup", "PageIsAdminSignupNotice", func() *config.Value[string] { return setting.Config().SignupNotice }}
	signinNotice = authNotice{"gitlgbt.signin_notice", "auth_notice.tab_signin", "PageIsAdminSigninNotice", func() *config.Value[string] { return setting.Config().SigninNotice }}

	SignupNotice     = showAuthNotice(signupNotice)
	SignupNoticePost = saveAuthNotice(signupNotice)
	SigninNotice     = showAuthNotice(signinNotice)
	SigninNoticePost = saveAuthNotice(signinNotice)
)

func renderAuthNotice(ctx *context.Context, n authNotice, message string, status int) {
	ctx.Data["Title"] = ctx.Tr(n.title)
	ctx.Data[n.flag] = true
	ctx.Data["NoticeMessage"] = message
	ctx.HTML(status, tplAuthNotice)
}

func showAuthNotice(n authNotice) func(ctx *context.Context) {
	return func(ctx *context.Context) {
		renderAuthNotice(ctx, n, n.value().Value(ctx), http.StatusOK)
	}
}

func saveAuthNotice(n authNotice) func(ctx *context.Context) {
	return func(ctx *context.Context) {
		form := web.GetForm(ctx).(*forms.AdminAuthNoticeForm)
		if ctx.HasError() {
			ctx.Flash.Error(ctx.Tr("auth_notice.invalid"), true)
			renderAuthNotice(ctx, n, form.Message, http.StatusUnprocessableEntity)
			return
		}
		value, err := json.Marshal(form.Message)
		if err == nil {
			err = system_model.SetSettings(ctx, map[string]string{n.key: string(value)})
		}
		if err != nil {
			ctx.ServerError("Save auth notice", err)
			return
		}
		config.GetDynGetter().InvalidateCache()
		ctx.Flash.Success(ctx.Tr("auth_notice.saved"))
		ctx.Redirect(setting.AppSubURL + ctx.Req.URL.EscapedPath())
	}
}
