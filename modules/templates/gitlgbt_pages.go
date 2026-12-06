// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package templates

import (
	"context"

	"forgejo.org/models/db"
	repo_model "forgejo.org/models/repo"
	webhook_model "forgejo.org/models/webhook"
	"forgejo.org/modules/optional"
	webhook_module "forgejo.org/modules/webhook"
)

func pageslgbt(ctx context.Context, repo *repo_model.Repository) string {
	if repo.IsPrivate {
		return ""
	}
	hooks, _ := db.Find[webhook_model.Webhook](ctx, webhook_model.ListWebhookOptions{RepoID: repo.ID, IsActive: optional.Some(true)})
	for _, h := range hooks {
		if h.Type == webhook_module.GIT_PAGES {
			return h.URL
		}
	}
	return ""
}
