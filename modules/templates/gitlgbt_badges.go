// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package templates

import (
	"context"

	org_model "forgejo.org/models/organization"
	user_model "forgejo.org/models/user"
	"forgejo.org/modules/log"
)

func GitlgbtUserBadges(ctx context.Context, subject any) []*user_model.Badge {
	var u *user_model.User
	switch v := subject.(type) {
	case *user_model.User:
		u = v
	case *org_model.Organization:
		u = (*user_model.User)(v)
	}
	if u == nil {
		return nil
	}
	badges, _, err := user_model.GetUserBadges(ctx, u)
	if err != nil {
		log.Error("GitlgbtUserBadges: %v", err)
		return nil
	}
	return badges
}
