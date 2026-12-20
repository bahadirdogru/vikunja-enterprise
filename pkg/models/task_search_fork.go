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
	"xorm.io/builder"
)

// The fork's additions to the task search in task_search.go. The upstream file only calls the hooks below, so that
// merging upstream changes to the search does not mean redoing fork code inside it.

// readableTasksQuery selects the ids of the tasks the auth can read in the scope of opts, narrowed by the parsed
// filters. It is the base of every report. It builds on query(), the function the task list uses, so a report can
// never reach a task the list would not show.
//
// Before calling query() it clears the taskSearchOptions fields that belong to the list only, which reports never
// applied:
//   - search: reports are not narrowed by a search string (and so never ranked by relevance);
//   - expand: no subtask root condition;
//   - uids: no CalDAV uid restriction;
//   - sortby and userProvidedSort: a report does not sort, and cf_ sorts are not resolved.
//
// When a merge adds a field to taskSearchOptions that query() reads, decide here whether reports clear it.
//
// It assumes no view is passed: TaskCollection.readableTasksQuery builds opts with getTaskFilterOptsFromCollection(tf,
// nil), so projectViewID is 0 and the task_buckets join is not pinned to a view. query() does not read projectViewID
// today; lastUpdated and Search do.
func (d *dbTaskSearcher) readableTasksQuery(opts *taskSearchOptions) (*builder.Builder, error) {
	scoped := *opts // shallow: the parsed filters are shared, and query() rewrites their field names in place
	scoped.search = ""
	scoped.expand = nil
	scoped.uids = nil
	scoped.sortby = nil
	scoped.userProvidedSort = false

	q, err := d.query(&scoped)
	if err != nil {
		return nil, err
	}

	query := builder.Select("tasks.id").From("tasks")
	if q == nil {
		// query() is nil when the scope is empty.
		return query.Where(builder.And(builder.In("tasks.id", []int64{}), taskNotDeletedCond("tasks"))), nil
	}
	// The join flag comes from query(), which reads it before the filter field names are rewritten.
	if q.joinTaskBuckets {
		query = query.LeftJoin("task_buckets", "task_buckets.task_id = tasks.id")
	}
	return query.Where(builder.And(q.cond, taskNotDeletedCond("tasks"))), nil
}
