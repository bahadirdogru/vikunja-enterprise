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
	"encoding/json"
	"sync"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/automation/spec"
	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

// emptyInstance removes every account of the fixtures, so the next account is the first one of the instance.
func emptyInstance(t *testing.T) {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	_, err := s.Where("id > 0").Delete(&user.User{})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
}

// registerSampleTestUser creates an account the way /register does: the user, the inbox and the saved filters.
func registerSampleTestUser(t *testing.T, username, language string) *user.User {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	u, err := RegisterUser(s, &user.User{
		Username: username,
		Email:    username + "@example.com",
		Password: "12345678",
		Language: language,
	})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	return u
}

func sampleProjectsOf(t *testing.T, userID int64) []*Project {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	marker := &SampleProject{}
	has, err := s.Where("user_id = ?", userID).Get(marker)
	require.NoError(t, err)
	if !has {
		return nil
	}
	projects := []*Project{}
	require.NoError(t, s.Where("id = ?", marker.ProjectID).Find(&projects))
	return projects
}

func sampleCount(t *testing.T, bean any, cond builder.Cond) int64 {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	if cond != nil {
		s.Where(cond)
	}
	n, err := s.Count(bean)
	require.NoError(t, err)
	return n
}

func userCreatedMessage(t *testing.T, u *user.User) *message.Message {
	t.Helper()
	payload, err := json.Marshal(&user.CreatedEvent{User: u})
	require.NoError(t, err)
	return message.NewMessage(watermill.NewUUID(), payload)
}

func TestSampleProject_FirstUserGetsEveryModule(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	emptyInstance(t)
	u := registerSampleTestUser(t, "first", "en")

	projectID, err := CreateSampleProjectIfFirstUser(u.ID)
	require.NoError(t, err)
	require.NotZero(t, projectID)

	s := db.NewSession()
	defer s.Close()

	p, err := GetProjectSimpleByID(s, projectID)
	require.NoError(t, err)
	assert.Equal(t, u.ID, p.OwnerID)
	assert.Equal(t, "Sample project", p.Title)
	assert.Contains(t, p.Description, "<p>")
	assert.NotEqual(t, p.ID, u.DefaultProjectID, "the inbox stays the default project")
	db.AssertExists(t, "projects", map[string]any{"id": u.DefaultProjectID, "owner_id": u.ID}, false)

	inProject := builder.Eq{"project_id": projectID}
	taskIDs := builder.Select("id").From("tasks").Where(inProject)

	// Tasks: descriptions, a done task, dates, priority, assignee, labels, relations and a comment.
	tasks := []*Task{}
	require.NoError(t, s.Where(inProject).Find(&tasks))
	require.GreaterOrEqual(t, len(tasks), 10)
	var done, dated, urgent int
	for _, task := range tasks {
		assert.NotEmpty(t, task.Title)
		assert.Contains(t, task.Description, "<p>", "task %q explains itself", task.Title)
		if task.Done {
			done++
		}
		if !task.StartDate.IsZero() && !task.EndDate.IsZero() {
			dated++
		}
		if !task.Done {
			assert.True(t, task.DueDate.IsZero(), "open task %q has no due date: it would become overdue and be mailed", task.Title)
		}
		if task.Priority >= 3 {
			urgent++
		}
	}
	assert.GreaterOrEqual(t, done, 1, "a done task")
	assert.GreaterOrEqual(t, dated, 1, "a task with start and end date")
	assert.GreaterOrEqual(t, urgent, 1, "a task with a high priority")
	assert.Positive(t, sampleCount(t, &TaskAssginee{}, builder.In("task_id", taskIDs)), "an assignee")
	assert.GreaterOrEqual(t, sampleCount(t, &LabelTask{}, builder.In("task_id", taskIDs)), int64(3), "labels on tasks")
	assert.GreaterOrEqual(t, sampleCount(t, &TaskRelation{}, builder.And(builder.In("task_id", taskIDs), builder.Eq{"relation_kind": RelationKindSubtask})), int64(2), "subtasks")
	assert.Positive(t, sampleCount(t, &TaskRelation{}, builder.And(builder.In("task_id", taskIDs), builder.Eq{"relation_kind": RelationKindBlocking})), "a blocking relation")
	assert.Positive(t, sampleCount(t, &TaskComment{}, builder.In("task_id", taskIDs)), "a comment")

	// Kanban: the default board with its columns and a task in a column other than the first, and the status board.
	views := []*ProjectView{}
	require.NoError(t, s.Where(inProject).Find(&views))
	var manual, status *ProjectView
	for _, v := range views {
		if v.ViewKind == ProjectViewKindKanban && v.BucketConfigurationMode == BucketConfigurationModeManual {
			manual = v
		}
		if v.ViewKind == ProjectViewKindKanban && v.BucketConfigurationMode == BucketConfigurationModeStatus {
			status = v
		}
	}
	require.NotNil(t, manual, "a Kanban view with buckets")
	require.NotNil(t, status, "a status board")
	assert.GreaterOrEqual(t, sampleCount(t, &Bucket{}, builder.Eq{"project_view_id": manual.ID}), int64(3))
	assert.Positive(t, sampleCount(t, &TaskBucket{}, builder.And(builder.Eq{"project_view_id": manual.ID}, builder.Neq{"bucket_id": manual.DefaultBucketID})),
		"a task outside the first column")

	// Custom fields: one of every type, each with a value on a task.
	fields := []*CustomField{}
	require.NoError(t, s.Where(inProject).Find(&fields))
	types := map[CustomFieldType]bool{}
	fieldIDs := []int64{}
	for _, f := range fields {
		types[f.Type] = true
		fieldIDs = append(fieldIDs, f.ID)
	}
	for _, typ := range []CustomFieldType{CustomFieldTypeText, CustomFieldTypeLongText, CustomFieldTypeNumber, CustomFieldTypeCurrency,
		CustomFieldTypeDate, CustomFieldTypeCheckbox, CustomFieldTypeSelect, CustomFieldTypeMultiSelect, CustomFieldTypeUser,
		CustomFieldTypeURL, CustomFieldTypeEmail, CustomFieldTypeRating, CustomFieldTypeProgress} {
		assert.True(t, types[typ], "a custom field of type %s", typ)
	}
	withValue := []int64{}
	require.NoError(t, s.Table("task_custom_field_values").Where(builder.In("custom_field_id", fieldIDs)).Distinct("custom_field_id").Cols("custom_field_id").Find(&withValue))
	assert.Len(t, withValue, len(fields), "every custom field has a value")

	// Workflow: statuses, a transition with a comment, one with an approval, tasks in several statuses, history.
	wf, err := getWorkflowByProject(s, projectID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), sampleCount(t, &WorkflowStatus{}, builder.Eq{"workflow_id": wf.ID}))
	assert.Positive(t, sampleCount(t, &WorkflowTransition{}, builder.Eq{"workflow_id": wf.ID, "require_comment": true}))
	approvalRules := []*WorkflowTransition{}
	require.NoError(t, s.Where("workflow_id = ? AND requires_approval = ?", wf.ID, true).Find(&approvalRules))
	require.Len(t, approvalRules, 1)
	require.NotNil(t, approvalRules[0].Approval)
	assert.Equal(t, []ApproverSource{{Type: ApproverSourceUser, ID: u.ID}}, approvalRules[0].Approval.Approvers)
	assert.True(t, approvalRules[0].Approval.AllowSelf, "the only user can approve their own request")
	inStatuses := []int64{}
	require.NoError(t, s.Table("task_statuses").Where(builder.In("task_id", taskIDs)).Distinct("status_id").Cols("status_id").Find(&inStatuses))
	assert.GreaterOrEqual(t, len(inStatuses), 4, "tasks in different statuses")
	assert.Positive(t, sampleCount(t, &TaskStatusHistory{}, builder.And(builder.In("task_id", taskIDs), builder.Neq{"comment": ""})), "a status change with a comment")
	assert.Zero(t, sampleCount(t, &ApprovalRequest{}, builder.In("task_id", taskIDs)), "no request is made: it would notify")

	// Automation: a rule that only runs when started by hand and a switched off one; nothing that leaves the instance.
	rules := []*AutomationRule{}
	require.NoError(t, s.Where(inProject).Find(&rules))
	require.Len(t, rules, 2)
	for _, r := range rules {
		assert.Equal(t, u.ID, r.OwnerID)
		if r.Enabled {
			assert.Equal(t, spec.TriggerManual, r.Trigger.Type, "the enabled rule never fires by itself")
		}
		for _, a := range r.Actions {
			assert.NotContains(t, []string{spec.ActionHTTPRequest, spec.ActionNotify, spec.ActionScriptRun, spec.ActionMove, spec.ActionApprovalRequest}, a.Type)
		}
	}
	assert.Equal(t, int64(1), sampleCount(t, &AutomationRule{}, builder.And(inProject, builder.Eq{"enabled": true})))

	// Dashboard: a project dashboard with several widgets.
	dashboards := []*Dashboard{}
	require.NoError(t, s.Where(inProject).Find(&dashboards))
	require.Len(t, dashboards, 1)
	assert.Equal(t, u.ID, dashboards[0].OwnerID)
	assert.GreaterOrEqual(t, sampleCount(t, &DashboardWidget{}, builder.Eq{"dashboard_id": dashboards[0].ID}), int64(5))

	// Form: present, switched off and not public.
	forms := []*Form{}
	require.NoError(t, s.Where(inProject).Find(&forms))
	require.Len(t, forms, 1)
	assert.False(t, forms[0].Enabled, "the form takes no submissions")
	assert.NotEqual(t, FormAccessPublic, forms[0].Access, "the form is not reachable without an account")
	assert.NotEmpty(t, forms[0].Fields)
}

func TestSampleProject_OnlyTheFirstUser(t *testing.T) {
	t.Run("later users get nothing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		emptyInstance(t)
		first := registerSampleTestUser(t, "first", "en")
		second := registerSampleTestUser(t, "second", "en")

		projectID, err := CreateSampleProjectIfFirstUser(second.ID)
		require.NoError(t, err)
		assert.Zero(t, projectID)
		assert.Equal(t, int64(1), sampleCount(t, &Project{}, builder.Eq{"owner_id": second.ID}), "only the inbox")
		assert.Zero(t, sampleCount(t, &SampleProject{}, nil))

		// The first user's event arriving late does not help either: there are two accounts now.
		projectID, err = CreateSampleProjectIfFirstUser(first.ID)
		require.NoError(t, err)
		assert.Zero(t, projectID)
	})
	t.Run("an instance that already has users gets nothing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		u := registerSampleTestUser(t, "newcomer", "en")

		projectID, err := CreateSampleProjectIfFirstUser(u.ID)
		require.NoError(t, err)
		assert.Zero(t, projectID)
		assert.Equal(t, int64(1), sampleCount(t, &Project{}, builder.Eq{"owner_id": u.ID}))
	})
	t.Run("switched off", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		emptyInstance(t)
		config.ServiceSampleProject.Set(false)
		t.Cleanup(func() { config.ServiceSampleProject.Set(true) })
		u := registerSampleTestUser(t, "first", "en")

		projectID, err := CreateSampleProjectIfFirstUser(u.ID)
		require.NoError(t, err)
		assert.Zero(t, projectID)
		assert.Equal(t, int64(1), sampleCount(t, &Project{}, builder.Eq{"owner_id": u.ID}))
		assert.Zero(t, sampleCount(t, &SampleProject{}, nil))
	})
}

func TestSampleProject_ListenerIsIdempotent(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	emptyInstance(t)
	u := registerSampleTestUser(t, "first", "en")
	listener := &CreateSampleProjectForFirstUser{}

	require.NoError(t, listener.Handle(userCreatedMessage(t, u)))
	require.Len(t, sampleProjectsOf(t, u.ID), 1)
	projects := sampleCount(t, &Project{}, builder.Eq{"owner_id": u.ID})
	assert.Equal(t, int64(2), projects, "the inbox and the sample")

	// A redelivered event, or the CLI and the listener both trying, makes no second sample.
	require.NoError(t, listener.Handle(userCreatedMessage(t, u)))
	projectID, err := CreateSampleProjectIfFirstUser(u.ID)
	require.NoError(t, err)
	assert.Zero(t, projectID)
	assert.Equal(t, projects, sampleCount(t, &Project{}, builder.Eq{"owner_id": u.ID}))
	assert.Equal(t, int64(1), sampleCount(t, &SampleProject{}, nil))

	// Deleting the sample does not bring it back.
	s := db.NewSession()
	defer s.Close()
	marker := &SampleProject{}
	_, err = s.Where("user_id = ?", u.ID).Get(marker)
	require.NoError(t, err)
	require.NoError(t, (&Project{ID: marker.ProjectID}).Delete(s, u))
	require.NoError(t, s.Commit())
	require.NoError(t, listener.Handle(userCreatedMessage(t, u)))
	assert.Equal(t, projects-1, sampleCount(t, &Project{}, builder.Eq{"owner_id": u.ID}))
}

func TestSampleProject_Turkish(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	emptyInstance(t)
	u := registerSampleTestUser(t, "ilk", "tr-TR")

	projectID, err := CreateSampleProjectIfFirstUser(u.ID)
	require.NoError(t, err)
	require.NotZero(t, projectID)

	s := db.NewSession()
	defer s.Close()
	p, err := GetProjectSimpleByID(s, projectID)
	require.NoError(t, err)
	assert.Equal(t, "Örnek proje", p.Title)
	db.AssertExists(t, "tasks", map[string]any{"project_id": projectID, "title": "Buradan başla: bu projeyi tanı"}, false)
	sampleViews := builder.Select("id").From("project_views").Where(builder.Eq{"project_id": projectID})
	assert.Equal(t, int64(1), sampleCount(t, &Bucket{}, builder.And(builder.Eq{"title": "Yapılıyor"}, builder.In("project_view_id", sampleViews))),
		"the Kanban columns of the sample are named in Turkish")
	wf, err := getWorkflowByProject(s, projectID)
	require.NoError(t, err)
	db.AssertExists(t, "workflow_statuses", map[string]any{"workflow_id": wf.ID, "title": "İncelemede"}, false)
	db.AssertExists(t, "custom_fields", map[string]any{"project_id": projectID, "title": "Bütçe"}, false)
	db.AssertExists(t, "dashboards", map[string]any{"project_id": projectID, "title": "Örnek proje özeti"}, false)
	db.AssertExists(t, "forms", map[string]any{"project_id": projectID, "title": "İstek formu"}, false)
	db.AssertExists(t, "automation_rules", map[string]any{"project_id": projectID, "title": "Acil olarak işaretle"}, false)
}

func TestSampleProject_UnknownLanguageFallsBackToEnglish(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	emptyInstance(t)
	u := registerSampleTestUser(t, "first", "de-DE")

	projectID, err := CreateSampleProjectIfFirstUser(u.ID)
	require.NoError(t, err)
	db.AssertExists(t, "projects", map[string]any{"id": projectID, "title": "Sample project"}, false)
}

func TestSampleProject_FailureLeavesNothingBehind(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	emptyInstance(t)
	u := registerSampleTestUser(t, "first", "en")
	// The second automation rule is refused, late in the build.
	previous := config.AutomationMaxRulesPerProject.GetInt()
	config.AutomationMaxRulesPerProject.Set(1)
	t.Cleanup(func() { config.AutomationMaxRulesPerProject.Set(previous) })

	projectID, err := CreateSampleProjectIfFirstUser(u.ID)
	require.Error(t, err)
	assert.Zero(t, projectID)
	assert.Equal(t, int64(1), sampleCount(t, &Project{}, builder.Eq{"owner_id": u.ID}), "only the inbox: the sample is rolled back")
	assert.Zero(t, sampleCount(t, &SampleProject{}, nil), "no marker, so a later attempt may still make it")
	db.AssertExists(t, "users", map[string]any{"id": u.ID}, false)

	// The listener swallows the error: the event must not be redelivered over and over.
	require.NoError(t, (&CreateSampleProjectForFirstUser{}).Handle(userCreatedMessage(t, u)))
}

func TestSampleProject_ConcurrentAttemptsMakeOneSample(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	emptyInstance(t)
	u := registerSampleTestUser(t, "first", "en")

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			// SQLite may refuse a concurrent writer with "database is locked"; what counts is the result.
			_, _ = CreateSampleProjectIfFirstUser(u.ID)
		})
	}
	wg.Wait()

	samples := sampleCount(t, &SampleProject{}, nil)
	assert.LessOrEqual(t, samples, int64(1))
	assert.Equal(t, 1+samples, sampleCount(t, &Project{}, builder.Eq{"owner_id": u.ID}), "the inbox and at most one sample")
	if config.DatabaseType.GetString() == "postgres" {
		// Row locks: the attempts wait for each other, the first one wins and the others see its marker.
		assert.Equal(t, int64(1), samples)
	}
}

func TestSampleProject_ListenerIsRegistered(t *testing.T) {
	RegisterListeners()
	found := false
	for _, l := range events.ListenersFor((&user.CreatedEvent{}).Name()) {
		if _, is := l.(*CreateSampleProjectForFirstUser); is {
			found = true
		}
	}
	assert.True(t, found, "the sample is made from the user.created event")
}

// The sample never mails the user: nothing it creates becomes overdue or has a reminder, and delivering the events it
// dispatches to the real listeners leaves no notification.
func TestSampleProject_SendsNothing(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	emptyInstance(t)
	u := registerSampleTestUser(t, "first", "en")
	RegisterListeners()
	events.ClearDispatchedEvents()

	projectID, err := CreateSampleProjectIfFirstUser(u.ID)
	require.NoError(t, err)
	require.NotZero(t, projectID)

	taskIDs := builder.Select("id").From("tasks").Where(builder.Eq{"project_id": projectID})
	assert.Zero(t, sampleCount(t, &TaskReminder{}, builder.In("task_id", taskIDs)), "no reminders")
	// The overdue mail goes out at the reminder time of the user: ask at that minute on the coming days.
	s := db.NewSession()
	stored, err := user.GetUserByID(s, u.ID)
	require.NoError(t, err)
	require.True(t, stored.OverdueTasksRemindersEnabled, "the mail would be sent: overdue reminders are on by default")
	loc, err := time.LoadLocation(stored.Timezone)
	require.NoError(t, err)
	at, err := time.Parse("15:04", stored.OverdueTasksRemindersTime)
	require.NoError(t, err)
	today := time.Now().In(loc)
	for _, days := range []int{0, 1, 3, 8, 30, 365} {
		when := time.Date(today.Year(), today.Month(), today.Day()+days, at.Hour(), at.Minute(), 0, 0, loc)
		overdue, err := getUndoneOverdueTasks(s, when, builder.Eq{"users.overdue_tasks_reminders_enabled": true})
		require.NoError(t, err)
		assert.Empty(t, overdue[u.ID], "no sample task is overdue %d days from now", days)
	}
	s.Close()

	names := []string{}
	for _, e := range []events.Event{&ProjectCreatedEvent{}, &TaskCreatedEvent{}, &TaskAssigneeCreatedEvent{}, &TaskCommentCreatedEvent{},
		&TaskRelationCreatedEvent{}, &TaskUpdatedEvent{}, &TasksBatchCreatedEvent{}} {
		names = append(names, e.Name())
	}
	delivered := 0
	for _, name := range names {
		for _, e := range events.GetDispatchedEvents(name) {
			for _, l := range events.ListenersFor(name) {
				events.TestListener(t, e, l)
				delivered++
			}
		}
	}
	assert.Positive(t, events.CountDispatchedEvents((&TaskCreatedEvent{}).Name()), "the sample's events were dispatched")
	assert.Positive(t, delivered)
	assert.Zero(t, sampleCount(t, &notifications.DatabaseNotification{}, builder.Eq{"notifiable_id": u.ID}), "no notification for the user")
}
