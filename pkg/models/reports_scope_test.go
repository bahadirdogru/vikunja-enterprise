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

package models

import (
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/web"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

// readableTaskIDs runs TaskCollection.readableTasksQuery, the base of every report, and returns the ids it selects.
func readableTaskIDs(t *testing.T, a web.Auth, tf *TaskCollection) ([]int64, error) {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	base, err := tf.readableTasksQuery(s, a)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	err = s.Table("tasks").Where(builder.In("tasks.id", base)).OrderBy("tasks.id").Cols("tasks.id").Find(&ids)
	return ids, err
}

// The set of tasks a report works on: these pin what the report scope does with the parts of a task collection
// that only the task list uses.
func TestReport_Scope(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	config.ReportsCacheTTL.Set(0)
	ResetReportCache()

	all, err := readableTaskIDs(t, cfUser1, &TaskCollection{ProjectID: 1})
	require.NoError(t, err)
	require.NotEmpty(t, all)

	t.Run("a search string in the collection is ignored", func(t *testing.T) {
		ids, err := readableTaskIDs(t, cfUser1, &TaskCollection{ProjectID: 1, Search: "no task has this title qzx"})
		require.NoError(t, err)
		assert.Equal(t, all, ids)
		ids, err = readableTaskIDs(t, cfUser1, &TaskCollection{ProjectID: 1, Search: "#1"})
		require.NoError(t, err)
		assert.Equal(t, all, ids)
	})

	t.Run("a cf_ sort is neither resolved nor applied", func(t *testing.T) {
		// Field 2 is readable by user 1, 999999 does not exist: neither is looked up, so neither fails.
		for _, field := range []string{"cf_2", "cf_999999"} {
			ids, err := readableTaskIDs(t, cfUser1, &TaskCollection{ProjectID: 1, SortBy: []string{field}, OrderBy: []string{"desc"}})
			require.NoError(t, err, field)
			assert.Equal(t, all, ids, field)
		}
	})
}
