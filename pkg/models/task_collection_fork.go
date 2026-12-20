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

// forkTaskFilter holds the fork's parsed filter kinds. It is embedded in taskFilter.
type forkTaskFilter struct {
	// Set for cf_<id> filters, see custom_field_filter.go.
	customField *customFieldFilter
	// Set for status and status_category filters, see workflow_filter.go.
	status *workflowStatusFilter
}

// The fork's expand values of a task collection. TaskCollectionExpandable.Validate accepts them.
const TaskCollectionExpandCustomFields TaskCollectionExpandable = `custom_fields`
const TaskCollectionExpandStatus TaskCollectionExpandable = `status`
const TaskCollectionExpandApprovals TaskCollectionExpandable = `approvals`

// readableTasksQuery selects the ids of the tasks the auth can read for this collection's project scope and filter.
// It follows ReadAll without the view and saved filter handling and builds its conditions with the same functions
// as the task search, so what it selects is what the task list shows.
func (tf *TaskCollection) readableTasksQuery(s *xorm.Session, a web.Auth) (*builder.Builder, error) {
	tf.pinToLinkShareProject(a)
	if tf.ProjectID < -1 {
		return nil, ErrProjectDoesNotExist{ID: tf.ProjectID}
	}

	opts, err := getTaskFilterOptsFromCollection(tf, nil)
	if err != nil {
		return nil, err
	}

	var projects []*Project
	if shareAuth, is := a.(*LinkSharing); is {
		project, err := GetProjectSimpleByID(s, shareAuth.ProjectID)
		if err != nil {
			return nil, err
		}
		projects = []*Project{project}
	} else {
		projects, err = getRelevantProjectsFromCollection(s, a, tf)
		if err != nil {
			return nil, err
		}
	}

	var hasFavoritesProject bool
	opts.projectIDs, hasFavoritesProject = getProjectIDsFromProjects(projects)
	searcher := &dbTaskSearcher{
		s:                   s,
		a:                   a,
		hasFavoritesProject: hasFavoritesProject,
	}
	return searcher.readableTasksQuery(opts)
}
