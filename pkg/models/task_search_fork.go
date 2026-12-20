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
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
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

// resolveForkSearchFields looks up the custom fields that the filters and sorts of opts name, checking that the auth
// can read them. It runs at the top of query(), before the subtask root condition clones the filters and before the
// conversion rewrites their field names.
func resolveForkSearchFields(s *xorm.Session, a web.Auth, opts *taskSearchOptions) error {
	if err := resolveCustomFieldFilters(s, a, opts.parsedFilters); err != nil {
		return err
	}
	return resolveCustomFieldSorts(s, a, opts.sortby)
}

// forkOrderPart is the ORDER BY part of a custom field (cf_<id>) or workflow status sort. ok is false for every other
// sort. The parts skip the NULLS LAST handling of the upstream sorts, they order their nulls themselves.
func forkOrderPart(param *sortParam) (part string, ok bool, err error) {
	if _, isCustomField := parseCustomFieldIdentifier(param.sortBy); isCustomField {
		if param.customField == nil {
			return "", true, ErrInvalidTaskField{TaskField: param.sortBy}
		}
		return customFieldOrderPart(param), true, nil
	}
	if param.sortBy == taskPropertyStatus {
		return workflowStatusOrderPart(param), true, nil
	}
	return "", false, nil
}

// forkFilterCond is the condition of a resolved custom field filter or a workflow status filter. ok is false for
// every other filter.
func forkFilterCond(f *taskFilter, includeNulls bool, taskAlias string) (cond builder.Cond, ok bool, err error) {
	switch {
	case f.customField != nil:
		cond, err = customFieldFilterCond(f, includeNulls, taskAlias)
		return cond, true, err
	case f.status != nil:
		return workflowStatusFilterCond(f, includeNulls, taskAlias), true, nil
	}
	return nil, false, nil
}

// withForkSortSelectCols appends the sort expressions of the custom field and status sorts to the select list of a
// DISTINCT query: Postgres wants the ORDER BY expressions of a DISTINCT query in the select list. added tells Search
// to select the columns itself, because Distinct(cols) would quote the sub-selects.
func withForkSortSelectCols(cols string, sorts []*sortParam, distinct bool) (out string, added bool) {
	if !distinct {
		return cols, false
	}
	for _, param := range sorts {
		if param.customField != nil {
			cols += ", " + customFieldSortExpr(param.customField)
			added = true
		}
		if param.sortBy == taskPropertyStatus {
			cols += ", " + workflowStatusSortExpr
			added = true
		}
	}
	return cols, added
}
