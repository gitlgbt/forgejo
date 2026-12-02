// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package admin

import (
	"errors"
	"net/http"

	user_model "forgejo.org/models/user"
	"forgejo.org/modules/util"
	"forgejo.org/services/context"
)

func AwardUserBadge(ctx *context.APIContext) {
	// swagger:operation PUT /admin/users/{username}/badges/{slug} admin adminAwardUserBadge
	// ---
	// summary: Award a badge to a user
	// parameters:
	// - name: username
	//   in: path
	//   description: username of the user
	//   type: string
	//   required: true
	// - name: slug
	//   in: path
	//   description: slug of the badge
	//   type: string
	//   required: true
	// responses:
	//   "204":
	//     "$ref": "#/responses/empty"
	//   "403":
	//     "$ref": "#/responses/forbidden"
	//   "404":
	//     "$ref": "#/responses/notFound"
	u, err := user_model.GetUserByName(ctx, ctx.Params(":username"))
	if err != nil {
		if user_model.IsErrUserNotExist(err) {
			ctx.NotFound()
			return
		}
		ctx.Error(http.StatusInternalServerError, "GetUserByName", err)
		return
	}

	err = user_model.AddUserBadge(ctx, u, &user_model.Badge{Slug: ctx.Params(":slug")})
	if err != nil && !errors.Is(err, util.ErrAlreadyExist) {
		if errors.Is(err, util.ErrNotExist) {
			ctx.NotFound()
			return
		}
		ctx.Error(http.StatusInternalServerError, "AddUserBadge", err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func RevokeUserBadge(ctx *context.APIContext) {
	// swagger:operation DELETE /admin/users/{username}/badges/{slug} admin adminRevokeUserBadge
	// ---
	// summary: Remove a badge from a user
	// parameters:
	// - name: username
	//   in: path
	//   description: username of the user
	//   type: string
	//   required: true
	// - name: slug
	//   in: path
	//   description: slug of the badge
	//   type: string
	//   required: true
	// responses:
	//   "204":
	//     "$ref": "#/responses/empty"
	//   "403":
	//     "$ref": "#/responses/forbidden"
	//   "404":
	//     "$ref": "#/responses/notFound"
	u, err := user_model.GetUserByName(ctx, ctx.Params(":username"))
	if err != nil {
		if user_model.IsErrUserNotExist(err) {
			ctx.NotFound()
			return
		}
		ctx.Error(http.StatusInternalServerError, "GetUserByName", err)
		return
	}

	if err := user_model.RemoveUserBadge(ctx, u, &user_model.Badge{Slug: ctx.Params(":slug")}); err != nil {
		ctx.Error(http.StatusInternalServerError, "RemoveUserBadge", err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
