// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package forms

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"forgejo.org/modules/web/middleware"
	"forgejo.org/services/context"

	"code.forgejo.org/go-chi/binding"
)

type AdminAuthNoticeForm struct {
	Message string `locale:"auth_notice.message"`
}

func (f *AdminAuthNoticeForm) Validate(req *http.Request, errs binding.Errors) binding.Errors {
	f.Message = strings.TrimSpace(strings.ReplaceAll(f.Message, "\r\n", "\n"))
	if utf8.RuneCountInString(f.Message) > 500 {
		errs.Add([]string{"Message"}, binding.ERR_MAX_SIZE, "MaxSize")
	}
	ctx := context.GetValidateContext(req)
	return middleware.Validate(errs, ctx.Data, f, ctx.Locale)
}
