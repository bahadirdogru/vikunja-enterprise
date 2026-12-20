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

	"xorm.io/xorm"
)

// TaskForkFields holds the fork's fields of a task. It is embedded in Task without a json tag, so encoding/json
// and huma flatten its fields into the task at the position of the embedding: the key order of a task response
// (and the ETag that hashes it) is the same as with the fields written out in Task. It has to stay exported,
// since huma skips unexported embedded structs.
//
// jinzhu/copier (addRelatedTasksToTasks) copies the embedded struct as one value, so statusColumnErr is copied
// along with the exported fields; related tasks never have it set.
type TaskForkFields struct {
	// Custom field values of this task. Only present when fetching tasks with the `expand` parameter set to `custom_fields`.
	CustomFields []*TaskCustomFieldSummary `xorm:"-" json:"custom_fields,omitempty" readOnly:"true" doc:"The custom field values of this task, only fields that have a value. Only present when requested via the custom_fields expand option."`

	// Workflow status of this task. Only present when fetching tasks with the `expand` parameter set to `status` and the task has a status.
	Status *TaskStatusSummary `xorm:"-" json:"status,omitempty" readOnly:"true" doc:"The workflow status of this task. Only present when requested via the status expand option and the task has one."`

	// Pending approval requests of this task. Only present when fetching tasks with the `expand` parameter set to `approvals`.
	Approvals *TaskApprovalsSummary `xorm:"-" json:"approvals,omitempty" readOnly:"true" doc:"Whether the task has pending approval requests. Only present when requested via the approvals expand option; never for link shares."`

	// Set by a creation in a status column whose transition was rejected, see workflow_kanban.go.
	statusColumnErr error
}

// addForkExpandToTasks fills the fork's expand options; addMoreInfoToTasks calls it for exactly these.
func addForkExpandToTasks(s *xorm.Session, a web.Auth, expandable TaskCollectionExpandable, taskIDs []int64, taskMap map[int64]*Task) error {
	switch expandable { //nolint:exhaustive // only the fork's expand options reach this
	case TaskCollectionExpandCustomFields:
		return addCustomFieldsToTasks(s, taskIDs, taskMap)
	case TaskCollectionExpandStatus:
		return addStatusToTasks(s, taskIDs, taskMap)
	case TaskCollectionExpandApprovals:
		if isLinkShareAuth(a) {
			return nil
		}
		return addApprovalsToTasks(s, taskIDs, taskMap)
	}
	return nil
}

// deleteForkDataOfTask removes the custom field values, workflow status data and approvals of a task that is
// deleted for good; hardDeleteTask calls it.
func deleteForkDataOfTask(s *xorm.Session, taskID int64) error {
	if err := deleteCustomFieldValuesForTask(s, taskID); err != nil {
		return err
	}
	if err := deleteTaskStatusData(s, taskID); err != nil {
		return err
	}
	return deleteApprovalsForTask(s, taskID)
}
