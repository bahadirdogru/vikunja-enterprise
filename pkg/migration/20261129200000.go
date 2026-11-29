// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package migration

import (
	"time"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

// sampleProjects20261129200000 records the sample project of an instance. Slot is always 1 and unique, so the
// database itself refuses a second sample, also when two attempts run at the same time.
type sampleProjects20261129200000 struct {
	ID        int64     `xorm:"bigint autoincr not null unique pk"`
	Slot      int64     `xorm:"bigint not null default 1 unique"`
	UserID    int64     `xorm:"bigint not null"`
	ProjectID int64     `xorm:"bigint not null"`
	Created   time.Time `xorm:"created not null"`
}

func (sampleProjects20261129200000) TableName() string {
	return "sample_projects"
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261129200000",
		Description: "Add the table that records the sample project of the first user",
		Migrate: func(tx *xorm.Engine) error {
			return tx.Sync( //nolint:forbidigo // brand-new table, nothing to drop
				sampleProjects20261129200000{},
			)
		},
		Rollback: func(tx *xorm.Engine) error {
			return tx.DropTables(sampleProjects20261129200000{})
		},
	})
}
