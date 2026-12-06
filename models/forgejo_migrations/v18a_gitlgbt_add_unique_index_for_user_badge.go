// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package forgejo_migrations

import (
	"code.forgejo.org/xorm/xorm"
	"code.forgejo.org/xorm/xorm/schemas"
)

type gitlgbtUserBadge struct {
	ID      int64 `xorm:"pk autoincr"`
	BadgeID int64
	UserID  int64
}

func (*gitlgbtUserBadge) TableName() string {
	return "user_badge"
}

func (*gitlgbtUserBadge) TableIndices() []*schemas.Index {
	unique := schemas.NewIndex("unique_user_badge", schemas.UniqueType)
	unique.AddColumn("user_id", "badge_id")
	return []*schemas.Index{unique}
}

func init() {
	registerMigration(&Migration{
		Description: "add unique constraint for user badge",
		Upgrade:     gitlgbtAddUniqueIndexForUserBadge,
	})
}

func gitlgbtAddUniqueIndexForUserBadge(x *xorm.Engine) error {
	type result struct {
		UserID  int64
		BadgeID int64
		Cnt     int
	}
	var results []result
	if err := x.Select("user_id, badge_id, count(*) as cnt").
		Table("user_badge").
		GroupBy("user_id, badge_id").
		Having("count(*) > 1").
		Find(&results); err != nil {
		return err
	}
	for _, r := range results {
		var ids []int64
		if err := x.SQL("SELECT id FROM user_badge WHERE user_id = ? AND badge_id = ? LIMIT ?", r.UserID, r.BadgeID, r.Cnt-1).Find(&ids); err != nil {
			return err
		}
		if _, err := x.Table("user_badge").In("id", ids).Delete(); err != nil {
			return err
		}
	}
	_, err := x.SyncWithOptions(xorm.SyncOptions{IgnoreDropIndices: true}, new(gitlgbtUserBadge))
	return err
}
