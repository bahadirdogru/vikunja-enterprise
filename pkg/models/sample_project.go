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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/automation/spec"
	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/i18n"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"

	"github.com/ThreeDotsLabs/watermill/message"
	"xorm.io/xorm"
)

// The first account of an empty instance gets a sample project that shows every module with filled-in examples
// (service.sampleproject). The seam is the user.created event, so no registration path calls into this file: /register,
// invite links, the admin interface, OpenID Connect and LDAP all create the account with user.CreateUser and dispatch
// the event after their transaction committed. `vikunja user create` calls CreateSampleProjectIfFirstUser itself,
// after its commit and before it dispatches the events: the process may end as soon as the command is done, and the
// listener, which still gets the event, then finds the sample made and only reads.
//
// The sample is built in a transaction of its own, after the account exists: a failure is logged and rolls back the
// sample only, never the registration. A row in sample_projects with the unique slot 1 is written first in that
// transaction, so the database refuses a second sample, also when the listener and the CLI, or a redelivered event,
// try at the same time. The row stays when the sample is deleted, so it never comes back.

// SampleProject records the sample project of the instance. There is at most one row: slot is always 1 and unique.
type SampleProject struct {
	ID        int64     `xorm:"bigint autoincr not null unique pk"`
	Slot      int64     `xorm:"bigint not null default 1 unique"`
	UserID    int64     `xorm:"bigint not null"`
	ProjectID int64     `xorm:"bigint not null"`
	Created   time.Time `xorm:"created not null"`
}

// TableName returns the table name of the sample project marker.
func (*SampleProject) TableName() string {
	return "sample_projects"
}

// CreateSampleProjectForFirstUser builds the sample project when the account of a user.created event is the first
// account of the instance.
type CreateSampleProjectForFirstUser struct{}

// Name defines the name for the CreateSampleProjectForFirstUser listener.
func (*CreateSampleProjectForFirstUser) Name() string {
	return "sample.project.create"
}

// Handle is executed when the event CreateSampleProjectForFirstUser listens on is fired. It never returns an error:
// the sample is optional, and a redelivery could not do better than the attempt that failed.
func (*CreateSampleProjectForFirstUser) Handle(msg *message.Message) error {
	event := &user.CreatedEvent{}
	if err := json.Unmarshal(msg.Payload, event); err != nil {
		log.Errorf("[sample project] could not read the user.created event: %s", err)
		return nil
	}
	if event.User == nil || event.User.ID == 0 {
		return nil
	}
	_, _ = CreateSampleProjectIfFirstUser(event.User.ID)
	return nil
}

// CreateSampleProjectIfFirstUser creates the sample project for the user when the sample is switched on, the user is
// the only account of the instance and no sample was made before. It returns the id of the new project, 0 when none
// was made. Errors are logged; the caller only needs them in tests.
func CreateSampleProjectIfFirstUser(userID int64) (projectID int64, err error) {
	if !config.ServiceSampleProject.GetBool() {
		return 0, nil
	}
	for attempt := 1; ; attempt++ {
		projectID, err = tryCreateSampleProject(userID)
		if err == nil {
			return projectID, nil
		}
		if sampleProjectExists() {
			// Somebody else made it in the meantime: the unique slot refused this attempt.
			log.Debugf("[sample project] not created for user %d: the instance already has one", userID)
			return 0, nil
		}
		// SQLite answers a transaction that read and then wants to write while another connection writes with an
		// immediate "database is locked" (busy_timeout does not help there). That is no reason to give up the sample:
		// try again, and the next attempt finds the sample of the other writer or makes it.
		if !isDatabaseBusy(err) || attempt >= sampleProjectAttempts {
			log.Errorf("[sample project] could not create the sample project for user %d: %s", userID, err)
			return 0, err
		}
		log.Debugf("[sample project] the database is busy, trying again (attempt %d): %s", attempt, err)
		time.Sleep(time.Duration(attempt) * sampleProjectRetryDelay)
	}
}

const sampleProjectAttempts = 5

var sampleProjectRetryDelay = 200 * time.Millisecond

// tryCreateSampleProject is one attempt in one transaction. Everything it wrote is rolled back when it fails.
func tryCreateSampleProject(userID int64) (projectID int64, err error) {
	s := db.NewSession()
	defer s.Close()
	defer func() {
		if err != nil {
			_ = s.Rollback()
			events.CleanupPending(s)
			projectID = 0
		}
	}()

	u, err := user.GetUserByID(s, userID)
	if err != nil {
		if user.IsErrUserDoesNotExist(err) || user.IsErrUserStatusError(err) {
			return 0, nil
		}
		return 0, err
	}
	if u.IsBot() {
		return 0, nil
	}
	others, err := s.Where("id != ?", u.ID).Count(&user.User{})
	if err != nil {
		return 0, err
	}
	if others > 0 {
		return 0, nil
	}
	exists, err := s.Exist(&SampleProject{})
	if err != nil || exists {
		return 0, err
	}

	// First, so a second attempt waits for this transaction and then fails on the unique slot.
	marker := &SampleProject{Slot: 1, UserID: u.ID}
	if _, err = s.Insert(marker); err != nil {
		return 0, err
	}

	p, err := buildSampleProject(s, u)
	if err != nil {
		return 0, err
	}
	marker.ProjectID = p.ID
	if _, err = s.ID(marker.ID).Cols("project_id").Update(marker); err != nil {
		return 0, err
	}
	if err = events.PendingHookError(s); err != nil {
		return 0, err
	}
	if err = s.Commit(); err != nil {
		return 0, err
	}
	events.DispatchPending(context.Background(), s)
	log.Infof("[sample project] created the sample project %d for the first user %d", p.ID, u.ID)
	return p.ID, nil
}

// isDatabaseBusy reports whether SQLite refused a write because another connection holds the lock.
func isDatabaseBusy(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "database is locked") || strings.Contains(msg, "database table is locked") ||
		strings.Contains(msg, "sqlite_busy") || strings.Contains(msg, "sqlite_locked")
}

func sampleProjectExists() bool {
	s := db.NewSession()
	defer s.Close()
	exists, err := s.Exist(&SampleProject{})
	return err == nil && exists
}

// sampleBuilder creates the parts of the sample as the user, through the same model methods the API uses.
type sampleBuilder struct {
	s    *xorm.Session
	u    *user.User
	lang string
	now  time.Time
	p    *Project
}

// t returns the text of a key below sample_project in the language of the user, English when it has none.
func (b *sampleBuilder) t(key string) string {
	return i18n.T(b.lang, "sample_project."+key)
}

// html turns the lines of a text into paragraphs, the format of task and project descriptions.
func (b *sampleBuilder) html(key string) string {
	var out strings.Builder
	for _, line := range strings.Split(b.t(key), "\n") {
		out.WriteString("<p>" + html.EscapeString(line) + "</p>")
	}
	return out.String()
}

// day is a time on a day relative to today, in the time zone of the user.
func (b *sampleBuilder) day(offset int, hour int) time.Time {
	y, m, d := b.now.Date()
	return time.Date(y, m, d+offset, hour, 0, 0, 0, b.now.Location())
}

func (b *sampleBuilder) wrap(part string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", part, err)
}

type sampleTasks struct {
	welcome, kanban, plan, bookRoom, agenda, customFields, status, approval, automation, form, dashboard, done *Task
}

func buildSampleProject(s *xorm.Session, u *user.User) (*Project, error) {
	loc := config.GetTimeZone()
	if u.Timezone != "" {
		if l, err := time.LoadLocation(u.Timezone); err == nil {
			loc = l
		}
	}
	b := &sampleBuilder{s: s, u: u, lang: u.Language, now: time.Now().In(loc)}

	b.p = &Project{
		Title:       b.t("project.title"),
		Description: b.html("project.description"),
		HexColor:    "1973ff",
	}
	if err := b.p.Create(s, u); err != nil {
		return nil, b.wrap("project", err)
	}

	labels, err := b.labels()
	if err != nil {
		return nil, b.wrap("labels", err)
	}
	tasks, err := b.tasks(labels)
	if err != nil {
		return nil, b.wrap("tasks", err)
	}
	if err = b.customFields(tasks); err != nil {
		return nil, b.wrap("custom fields", err)
	}
	statuses, err := b.workflow(tasks)
	if err != nil {
		return nil, b.wrap("workflow", err)
	}
	if err = b.form(statuses); err != nil {
		return nil, b.wrap("form", err)
	}
	if err = b.dashboard(); err != nil {
		return nil, b.wrap("dashboard", err)
	}
	// Last: a rule that exists while the tasks are made would put their events into the automation outbox.
	if err = b.automation(); err != nil {
		return nil, b.wrap("automation", err)
	}
	return b.p, nil
}

type sampleLabels struct {
	important, idea, waiting *Label
}

func (b *sampleBuilder) labels() (*sampleLabels, error) {
	l := &sampleLabels{
		important: &Label{Title: b.t("labels.important"), HexColor: "e8445a"},
		idea:      &Label{Title: b.t("labels.idea"), HexColor: "ffbe0b"},
		waiting:   &Label{Title: b.t("labels.waiting"), HexColor: "8f9bb3"},
	}
	for _, label := range []*Label{l.important, l.idea, l.waiting} {
		if err := label.Create(b.s, b.u); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// kanbanBuckets returns the default Kanban view of the project and its columns in order (to do, doing, done).
func (b *sampleBuilder) kanbanBuckets() (*ProjectView, []*Bucket, error) {
	for _, v := range b.p.Views {
		if v.ViewKind != ProjectViewKindKanban || v.BucketConfigurationMode != BucketConfigurationModeManual {
			continue
		}
		buckets := []*Bucket{}
		err := b.s.Where("project_view_id = ?", v.ID).OrderBy("position ASC, id ASC").Find(&buckets)
		return v, buckets, err
	}
	return nil, nil, errors.New("the project has no Kanban view")
}

func (b *sampleBuilder) task(key string, t *Task) (*Task, error) {
	t.Title = b.t("tasks." + key + ".title")
	t.Description = b.html("tasks." + key + ".description")
	t.ProjectID = b.p.ID
	if err := t.Create(b.s, b.u); err != nil {
		return nil, fmt.Errorf("task %s: %w", key, err)
	}
	return t, nil
}

//nolint:gocyclo // a flat list of examples
func (b *sampleBuilder) tasks(labels *sampleLabels) (*sampleTasks, error) {
	_, buckets, err := b.kanbanBuckets()
	if err != nil {
		return nil, err
	}
	var doing int64
	if len(buckets) > 1 {
		doing = buckets[1].ID
	}

	// Only done tasks have a due date: an open task with one would become overdue a few days after the
	// registration, and the overdue reminder (on by default) would then mail the user every day. Open tasks get
	// start and end dates instead, which the Gantt view shows and no reminder reads. No task gets a reminder.
	ts := &sampleTasks{}
	steps := []struct {
		key  string
		dst  **Task
		task *Task
	}{
		{"welcome", &ts.welcome, &Task{}},
		{"kanban", &ts.kanban, &Task{BucketID: doing}},
		{"plan", &ts.plan, &Task{Priority: 3, StartDate: b.day(0, 9), EndDate: b.day(3, 17), PercentDone: 0.3, BucketID: doing}},
		{"book_room", &ts.bookRoom, &Task{Done: true, DueDate: b.day(-1, 12)}},
		{"agenda", &ts.agenda, &Task{Priority: 2, StartDate: b.day(1, 9), EndDate: b.day(2, 12)}},
		{"custom_fields", &ts.customFields, &Task{StartDate: b.day(2, 9), EndDate: b.day(7, 17)}},
		{"status", &ts.status, &Task{Priority: 2}},
		{"approval", &ts.approval, &Task{Priority: 3, StartDate: b.day(0, 9), EndDate: b.day(5, 17)}},
		{"automation", &ts.automation, &Task{Priority: 1}},
		{"form", &ts.form, &Task{}},
		{"dashboard", &ts.dashboard, &Task{}},
		{"done", &ts.done, &Task{Done: true, DueDate: b.day(-2, 17)}},
	}
	for _, st := range steps {
		if *st.dst, err = b.task(st.key, st.task); err != nil {
			return nil, err
		}
	}

	for _, id := range []int64{ts.plan.ID, ts.agenda.ID, ts.approval.ID} {
		if err = (&TaskAssginee{TaskID: id, UserID: b.u.ID}).Create(b.s, b.u); err != nil {
			return nil, err
		}
	}

	taskLabels := []struct {
		task  *Task
		label *Label
	}{
		{ts.welcome, labels.idea},
		{ts.kanban, labels.idea},
		{ts.plan, labels.important},
		{ts.plan, labels.idea},
		{ts.approval, labels.important},
		{ts.form, labels.waiting},
	}
	for _, tl := range taskLabels {
		if err = (&LabelTask{TaskID: tl.task.ID, LabelID: tl.label.ID}).Create(b.s, b.u); err != nil {
			return nil, err
		}
	}

	relations := []*TaskRelation{
		{TaskID: ts.plan.ID, OtherTaskID: ts.bookRoom.ID, RelationKind: RelationKindSubtask},
		{TaskID: ts.plan.ID, OtherTaskID: ts.agenda.ID, RelationKind: RelationKindSubtask},
		{TaskID: ts.plan.ID, OtherTaskID: ts.form.ID, RelationKind: RelationKindBlocking},
		{TaskID: ts.welcome.ID, OtherTaskID: ts.dashboard.ID, RelationKind: RelationKindRelated},
	}
	for _, rel := range relations {
		if err = rel.Create(b.s, b.u); err != nil {
			return nil, err
		}
	}

	if config.ServiceEnableTaskComments.GetBool() {
		comment := &TaskComment{TaskID: ts.welcome.ID, Comment: "<p>" + html.EscapeString(b.t("comments.welcome")) + "</p>"}
		if err = comment.Create(b.s, b.u); err != nil {
			return nil, err
		}
	}
	return ts, nil
}

func (b *sampleBuilder) customFields(ts *sampleTasks) error {
	two := 2
	zero := 0
	five := 5
	zeroF := 0.0
	hundred := 100.0
	currency := "USD"
	if strings.HasPrefix(strings.ToLower(b.lang), "tr") {
		currency = "TRY"
	}
	option := func(key string) *CustomFieldOption {
		return &CustomFieldOption{Title: b.t("custom_fields.options." + key)}
	}
	fields := []*CustomField{
		{Type: CustomFieldTypeText, Title: b.t("custom_fields.text")},
		{Type: CustomFieldTypeLongText, Title: b.t("custom_fields.long_text")},
		{Type: CustomFieldTypeNumber, Title: b.t("custom_fields.number"), Config: &CustomFieldConfig{Precision: &zero}},
		{Type: CustomFieldTypeCurrency, Title: b.t("custom_fields.currency"), Config: &CustomFieldConfig{Precision: &two, Currency: currency}},
		{Type: CustomFieldTypeDate, Title: b.t("custom_fields.date")},
		{Type: CustomFieldTypeCheckbox, Title: b.t("custom_fields.checkbox")},
		{Type: CustomFieldTypeSelect, Title: b.t("custom_fields.select"), Options: []*CustomFieldOption{
			{Title: b.t("custom_fields.options.design"), Color: "#e8445a"},
			{Title: b.t("custom_fields.options.development"), Color: "#1973ff"},
			{Title: b.t("custom_fields.options.marketing"), Color: "#ffbe0b"},
		}},
		{Type: CustomFieldTypeMultiSelect, Title: b.t("custom_fields.multi_select"), Options: []*CustomFieldOption{
			option("web"), option("mobile"), option("desktop"),
		}},
		{Type: CustomFieldTypeUser, Title: b.t("custom_fields.user")},
		{Type: CustomFieldTypeURL, Title: b.t("custom_fields.url")},
		{Type: CustomFieldTypeEmail, Title: b.t("custom_fields.email")},
		{Type: CustomFieldTypeRating, Title: b.t("custom_fields.rating"), Config: &CustomFieldConfig{MaxRating: &five}},
		{Type: CustomFieldTypeProgress, Title: b.t("custom_fields.progress"), Config: &CustomFieldConfig{Min: &zeroF, Max: &hundred}},
	}
	for _, f := range fields {
		f.ProjectID = b.p.ID
		if err := f.Create(b.s, b.u); err != nil {
			return fmt.Errorf("field %s: %w", f.Type, err)
		}
	}

	byType := make(map[CustomFieldType]*CustomField, len(fields))
	for _, f := range fields {
		byType[f.Type] = f
	}
	selectField, multiField := byType[CustomFieldTypeSelect], byType[CustomFieldTypeMultiSelect]

	values := []struct {
		task  *Task
		field CustomFieldType
		value any
	}{
		{ts.customFields, CustomFieldTypeText, b.t("custom_fields.values.customer")},
		{ts.customFields, CustomFieldTypeLongText, b.t("custom_fields.values.notes")},
		{ts.customFields, CustomFieldTypeNumber, 5},
		{ts.customFields, CustomFieldTypeCurrency, 1500.5},
		{ts.customFields, CustomFieldTypeDate, b.day(14, 12).Format(time.RFC3339)},
		{ts.customFields, CustomFieldTypeCheckbox, true},
		{ts.customFields, CustomFieldTypeSelect, selectField.Options[1].ID},
		{ts.customFields, CustomFieldTypeMultiSelect, []int64{multiField.Options[0].ID, multiField.Options[1].ID}},
		{ts.customFields, CustomFieldTypeUser, []int64{b.u.ID}},
		{ts.customFields, CustomFieldTypeURL, "https://example.com"},
		{ts.customFields, CustomFieldTypeEmail, "contact@example.com"},
		{ts.customFields, CustomFieldTypeRating, 4},
		{ts.customFields, CustomFieldTypeProgress, 60},
		// A second task with a few values, so reports and filters have something to compare.
		{ts.plan, CustomFieldTypeNumber, 3},
		{ts.plan, CustomFieldTypeCurrency, 400},
		{ts.plan, CustomFieldTypeSelect, selectField.Options[0].ID},
		{ts.plan, CustomFieldTypeRating, 5},
	}
	for _, val := range values {
		v := &CustomFieldValue{TaskID: val.task.ID, CustomFieldID: byType[val.field].ID, Value: val.value}
		if err := v.Update(b.s, b.u); err != nil {
			return fmt.Errorf("value of %s: %w", val.field, err)
		}
	}
	return nil
}

type sampleStatuses struct {
	todo, inProgress, inReview, done, cancelled int64
}

func (b *sampleBuilder) workflow(ts *sampleTasks) (*sampleStatuses, error) {
	wf := &Workflow{
		ProjectID: b.p.ID,
		Statuses: []*WorkflowStatus{
			{ID: -1, Title: b.t("statuses.todo"), Color: "#8f9bb3", Category: WorkflowCategoryOpen, IsInitial: true},
			{ID: -2, Title: b.t("statuses.in_progress"), Color: "#1973ff", Category: WorkflowCategoryInProgress},
			{ID: -3, Title: b.t("statuses.in_review"), Color: "#ffbe0b", Category: WorkflowCategoryInProgress},
			{ID: -4, Title: b.t("statuses.done"), Color: "#1fb35a", Category: WorkflowCategoryDone},
			{ID: -5, Title: b.t("statuses.cancelled"), Color: "#e8445a", Category: WorkflowCategoryCancelled},
		},
		Transitions: []*WorkflowTransition{
			{FromStatusID: -2, ToStatusID: -3, Title: b.t("statuses.send_to_review"), MinPermission: WorkflowTransitionPermissionWrite, RequireComment: true},
			{FromStatusID: -3, ToStatusID: -4, Title: b.t("statuses.complete"), MinPermission: WorkflowTransitionPermissionWrite, RequiresApproval: true,
				Approval: &TransitionApproval{
					Mode:             ApprovalModeAny,
					Approvers:        []ApproverSource{{Type: ApproverSourceUser, ID: b.u.ID}},
					RejectedStatusID: -2,
					AllowSelf:        true,
					DueIn:            "3d",
				}},
		},
	}
	if err := wf.Update(b.s, b.u); err != nil {
		return nil, err
	}
	// The statuses come back in the submitted order.
	st := &sampleStatuses{}
	ids := make([]int64, 0, len(wf.Statuses))
	for _, status := range wf.Statuses {
		ids = append(ids, status.ID)
	}
	if len(ids) != 5 {
		return nil, fmt.Errorf("the workflow has %d statuses, expected 5", len(ids))
	}
	st.todo, st.inProgress, st.inReview, st.done, st.cancelled = ids[0], ids[1], ids[2], ids[3], ids[4]

	changes := []struct {
		task    *Task
		to      int64
		comment string
	}{
		{ts.plan, st.inProgress, ""},
		{ts.kanban, st.inProgress, ""},
		{ts.status, st.inProgress, ""},
		{ts.approval, st.inProgress, ""},
		{ts.approval, st.inReview, b.t("comments.review")},
		{ts.dashboard, st.cancelled, ""},
	}
	for _, c := range changes {
		change := &TaskStatusChange{TaskID: c.task.ID, ToStatusID: c.to, Comment: c.comment}
		can, err := change.CanCreate(b.s, b.u)
		if err != nil {
			return nil, err
		}
		if !can {
			return nil, ErrGenericForbidden{}
		}
		if err = change.Create(b.s, b.u); err != nil {
			return nil, err
		}
		if change.Approval != nil {
			return nil, errors.New("a status change of the sample asked for an approval")
		}
	}

	board := &ProjectView{
		ProjectID:               b.p.ID,
		Title:                   b.t("views.status_board"),
		ViewKind:                ProjectViewKindKanban,
		Position:                500,
		BucketConfigurationMode: BucketConfigurationModeStatus,
	}
	if err := board.Create(b.s, b.u); err != nil {
		return nil, err
	}
	return st, nil
}

func (b *sampleBuilder) form(st *sampleStatuses) error {
	if !config.FormsEnabled.GetBool() {
		return nil
	}
	var area string
	fields := []*CustomField{}
	if err := b.s.Where("project_id = ? AND type = ?", b.p.ID, CustomFieldTypeSelect).Find(&fields); err != nil {
		return err
	}
	if len(fields) > 0 {
		area = workflowCustomFieldName(fields[0].ID)
	}
	f := &Form{
		ProjectID:   b.p.ID,
		Title:       b.t("form.title"),
		Description: b.html("form.description"),
		// Not public and switched off: the sample must not open the instance to anybody.
		Access:  FormAccessMembers,
		Enabled: false,
		Fields: []*FormField{
			{Target: FormTargetTitle, Label: b.t("form.fields.title"), Required: true},
			{Target: FormTargetDescription, Label: b.t("form.fields.description")},
			{Target: FormTargetPriority, Label: b.t("form.fields.priority")},
		},
		Settings: &FormSettings{
			InitialStatusID: st.todo,
			SuccessMessage:  b.t("form.success"),
			SubmitAnother:   true,
		},
	}
	if area != "" {
		f.Fields = append(f.Fields, &FormField{Target: area, Label: b.t("form.fields.area")})
	}
	return f.Create(b.s, b.u)
}

func (b *sampleBuilder) dashboard() error {
	w := func(key string) string { return b.t("dashboard.widgets." + key) }
	d := &Dashboard{
		Title:       b.t("dashboard.title"),
		Description: b.t("dashboard.description"),
		ProjectID:   b.p.ID,
		Widgets: []*DashboardWidget{
			{Type: WidgetTypeText, Title: w("intro"), X: 0, Y: 0, W: 4, H: 3, Config: map[string]any{"text": w("intro_text")}},
			{Type: WidgetTypeNumber, Title: w("open"), X: 4, Y: 0, W: 4, H: 3, Config: map[string]any{"request": map[string]any{"filter": "done = false"}}},
			{Type: WidgetTypeDonut, Title: w("by_status"), X: 8, Y: 0, W: 4, H: 3, Config: map[string]any{"request": map[string]any{"group_by": "status"}}},
			{Type: WidgetTypeBar, Title: w("by_priority"), X: 0, Y: 3, W: 6, H: 4, Config: map[string]any{"request": map[string]any{"group_by": "priority"}}},
			{Type: WidgetTypeCreatedVsDone, Title: w("created_vs_done"), X: 6, Y: 3, W: 6, H: 4, Config: map[string]any{"bucket": "day", "from": "now-14d", "to": "now"}},
			{Type: WidgetTypeTaskList, Title: w("upcoming"), X: 0, Y: 7, W: 12, H: 4, Config: map[string]any{
				"filter": "done = false && start_date > 0001-01-01", "sort_by": []string{"start_date"}, "order_by": []string{"asc"}, "limit": 10,
			}},
		},
	}
	return d.Create(b.s, b.u)
}

func (b *sampleBuilder) automation() error {
	if !config.AutomationEnabled.GetBool() {
		return nil
	}
	rules := []*AutomationRule{
		{
			Title:       b.t("automation.manual.title"),
			Description: b.t("automation.manual.description"),
			// Runs only when somebody starts it on a task, and only changes that task.
			Enabled: true,
			Trigger: spec.Trigger{Type: spec.TriggerManual, Options: map[string]any{"label": b.t("automation.manual.title")}},
			Actions: []*spec.Action{
				{Type: spec.ActionSetField, Params: map[string]any{"field": "priority", "value": 4}},
				{Type: spec.ActionAddComment, Params: map[string]any{"text": b.t("automation.manual.comment")}},
			},
		},
		{
			Title:       b.t("automation.completed.title"),
			Description: b.t("automation.completed.description"),
			Enabled:     false,
			Trigger:     spec.Trigger{Type: spec.TriggerTaskCompleted},
			Actions: []*spec.Action{
				{Type: spec.ActionAddComment, Params: map[string]any{"text": b.t("automation.completed.comment")}},
			},
		},
	}
	for _, r := range rules {
		r.ProjectID = b.p.ID
		if err := r.Create(b.s, b.u); err != nil {
			return err
		}
	}
	return nil
}
