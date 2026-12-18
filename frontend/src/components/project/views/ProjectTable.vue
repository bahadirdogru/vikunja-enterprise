<template>
	<ProjectWrapper
		class="project-table"
		:is-loading-project="isLoadingProject"
		:project-id="projectId"
		:view-id
	>
		<template #header>
			<div class="filter-container">
				<Popup
					placement="bottom-start"
					:anchor="columnsTriggerEl"
				>
					<template #trigger="{toggle}">
						<XButton
							ref="columnsTrigger"
							icon="th"
							variant="secondary"
							class="mie-2"
							@click.prevent.stop="toggle()"
						>
							{{ $t('project.table.columns') }}
						</XButton>
					</template>
					<template #content="{isOpen}">
						<Card
							class="columns-filter"
							:class="{'is-open': isOpen}"
						>
							<FancyCheckbox v-model="activeColumns.index">
								#
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.done">
								{{ $t('task.attributes.done') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.project">
								{{ $t('task.attributes.project') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.title">
								{{ $t('task.attributes.title') }}
							</FancyCheckbox>
							<FancyCheckbox
								v-if="hasWorkflow"
								v-model="statusColumnShown"
							>
								{{ $t('workflow.task.label') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.priority">
								{{ $t('task.attributes.priority') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.labels">
								{{ $t('task.attributes.labels') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.assignees">
								{{ $t('task.attributes.assignees') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.commentCount">
								{{ $t('task.attributes.commentCount') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.dueDate">
								{{ $t('task.attributes.dueDate') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.startDate">
								{{ $t('task.attributes.startDate') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.endDate">
								{{ $t('task.attributes.endDate') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.percentDone">
								{{ $t('task.attributes.percentDone') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.doneAt">
								{{ $t('task.attributes.doneAt') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.created">
								{{ $t('task.attributes.created') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.updated">
								{{ $t('task.attributes.updated') }}
							</FancyCheckbox>
							<FancyCheckbox v-model="activeColumns.createdBy">
								{{ $t('task.attributes.createdBy') }}
							</FancyCheckbox>
							<template v-if="customFields.length > 0">
								<p class="columns-filter__divider">
									{{ $t('customFields.display.columnsHeading') }}
								</p>
								<CustomFieldPicker
									:fields="customFields"
									:is-selected="isCustomColumnActive"
									@toggle="setCustomColumn"
								/>
							</template>
						</Card>
					</template>
				</Popup>
				<FilterPopup
					v-if="!isSavedFilterProject({id: projectId})"
					v-model="params"
					:view
					@update:modelValue="taskList.loadTasks()"
				/>
			</div>
		</template>

		<template #default>
			<div
				:class="{'is-loading': loading}"
				class="loader-container"
			>
				<Card
					:padding="false"
					:has-content="false"
				>
					<div class="has-horizontal-overflow">
						<table class="table has-actions is-hoverable is-fullwidth mbe-0">
							<thead>
								<tr>
									<th
										v-if="activeColumns.index"
										:aria-sort="ariaSort('index')"
									>
										#
										<Sort
											:order="sortBy.index"
											label="#"
											@click="sort('index', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.done"
										:aria-sort="ariaSort('done')"
									>
										{{ $t('task.attributes.done') }}
										<Sort
											:order="sortBy.done"
											:label="$t('task.attributes.done')"
											@click="sort('done', $event)"
										/>
									</th>
									<th v-if="activeColumns.project">
										{{ $t('task.attributes.project') }}
									</th>
									<th
										v-if="activeColumns.title"
										:aria-sort="ariaSort('title')"
									>
										{{ $t('task.attributes.title') }}
										<Sort
											:order="sortBy.title"
											:label="$t('task.attributes.title')"
											@click="sort('title', $event)"
										/>
									</th>
									<th
										v-if="showStatusColumn"
										:aria-sort="ariaSort('status')"
									>
										{{ $t('workflow.task.label') }}
										<Sort
											:order="sortBy.status"
											:label="$t('workflow.task.label')"
											@click="sort('status', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.priority"
										:aria-sort="ariaSort('priority')"
									>
										{{ $t('task.attributes.priority') }}
										<Sort
											:order="sortBy.priority"
											:label="$t('task.attributes.priority')"
											@click="sort('priority', $event)"
										/>
									</th>
									<th v-if="activeColumns.labels">
										{{ $t('task.attributes.labels') }}
									</th>
									<th v-if="activeColumns.assignees">
										{{ $t('task.attributes.assignees') }}
									</th>
									<th
										v-if="activeColumns.dueDate"
										:aria-sort="ariaSort('due_date')"
									>
										{{ $t('task.attributes.dueDate') }}
										<Sort
											:order="sortBy.due_date"
											:label="$t('task.attributes.dueDate')"
											@click="sort('due_date', $event)"
										/>
									</th>
									<th v-if="activeColumns.commentCount">
										{{ $t('task.attributes.commentCount') }}
									</th>
									<th
										v-if="activeColumns.startDate"
										:aria-sort="ariaSort('start_date')"
									>
										{{ $t('task.attributes.startDate') }}
										<Sort
											:order="sortBy.start_date"
											:label="$t('task.attributes.startDate')"
											@click="sort('start_date', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.endDate"
										:aria-sort="ariaSort('end_date')"
									>
										{{ $t('task.attributes.endDate') }}
										<Sort
											:order="sortBy.end_date"
											:label="$t('task.attributes.endDate')"
											@click="sort('end_date', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.percentDone"
										:aria-sort="ariaSort('percent_done')"
									>
										{{ $t('task.attributes.percentDone') }}
										<Sort
											:order="sortBy.percent_done"
											:label="$t('task.attributes.percentDone')"
											@click="sort('percent_done', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.doneAt"
										:aria-sort="ariaSort('done_at')"
									>
										{{ $t('task.attributes.doneAt') }}
										<Sort
											:order="sortBy.done_at"
											:label="$t('task.attributes.doneAt')"
											@click="sort('done_at', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.created"
										:aria-sort="ariaSort('created')"
									>
										{{ $t('task.attributes.created') }}
										<Sort
											:order="sortBy.created"
											:label="$t('task.attributes.created')"
											@click="sort('created', $event)"
										/>
									</th>
									<th
										v-if="activeColumns.updated"
										:aria-sort="ariaSort('updated')"
									>
										{{ $t('task.attributes.updated') }}
										<Sort
											:order="sortBy.updated"
											:label="$t('task.attributes.updated')"
											@click="sort('updated', $event)"
										/>
									</th>
									<th v-if="activeColumns.createdBy">
										{{ $t('task.attributes.createdBy') }}
									</th>
									<th
										v-for="field in customColumns"
										:key="`cf-${field.id}`"
										:aria-sort="isSortableCustomFieldType(field.type) ? ariaSort(customFieldSortKey(field.id)) : undefined"
									>
										{{ field.title }}
										<Sort
											v-if="isSortableCustomFieldType(field.type)"
											:order="sortBy[customFieldSortKey(field.id)]"
											:label="field.title"
											@click="sort(customFieldSortKey(field.id), $event)"
										/>
									</th>
								</tr>
							</thead>
							<tbody>
								<tr
									v-for="t in tasks"
									:key="t.id"
									:aria-selected="canWrite ? selection.isSelected(t.id) : undefined"
									:tabindex="canWrite ? 0 : undefined"
									v-bind="selection.rowListeners(t.id)"
									@keydown="toggleFocusedRow(t.id, $event)"
								>
									<td v-if="activeColumns.index">
										<RouterLink :to="taskDetailRoutes[t.id]">
											{{ getTaskIdentifier(t) }}
										</RouterLink>
									</td>
									<td v-if="activeColumns.done">
										<Done
											:is-done="t.done"
											variant="small"
										/>
									</td>
									<td v-if="activeColumns.project">
										<RouterLink
											v-if="projectList.projects[t.project_id]"
											:to="{ name: 'project.index', params: { projectId: t.project_id } }"
										>
											{{ projectList.projects[t.project_id].title }}
										</RouterLink>
									</td>
									<td v-if="activeColumns.title">
										<TaskGlanceTooltip :task="t">
											<RouterLink :to="taskDetailRoutes[t.id]">
												{{ t.title }}
											</RouterLink>
										</TaskGlanceTooltip>
									</td>
									<td v-if="showStatusColumn">
										<WorkflowStatusBadge
											v-if="statusBadgeOf(t.status)"
											:status="statusBadgeOf(t.status)!"
										/>
										<ApprovalMarker
											v-if="t.approvals?.has_pending"
											:count="t.approvals.pending_count"
											class="mis-1"
										/>
									</td>
									<td v-if="activeColumns.priority">
										<PriorityLabel
											:priority="t.priority"
											:show-all="true"
										/>
									</td>
									<td v-if="activeColumns.labels">
										<Labels :labels="t.labels" />
									</td>
									<td v-if="activeColumns.assignees">
										<AssigneeList
											v-if="t.assignees.length > 0"
											:assignees="t.assignees"
											:avatar-size="28"
											class="mis-1"
											:inline="true"
										/>
									</td>
									<DateTableCell
										v-if="activeColumns.dueDate"
										:date="t.due_date"
									/>
									<td v-if="activeColumns.commentCount">
										<CommentCount :task="t" />
									</td>
									<DateTableCell
										v-if="activeColumns.startDate"
										:date="t.start_date"
									/>
									<DateTableCell
										v-if="activeColumns.endDate"
										:date="t.end_date"
									/>
									<td v-if="activeColumns.percentDone">
										{{ t.percent_done * 100 }}%
									</td>
									<DateTableCell
										v-if="activeColumns.doneAt"
										:date="t.done_at"
									/>
									<DateTableCell
										v-if="activeColumns.created"
										:date="t.created"
									/>
									<DateTableCell
										v-if="activeColumns.updated"
										:date="t.updated"
									/>
									<td v-if="activeColumns.createdBy">
										<User
											:avatar-size="27"
											:show-username="false"
											:user="t.created_by ?? {}"
										/>
									</td>
									<td
										v-for="field in customColumns"
										:key="`cf-${field.id}`"
									>
										<CustomFieldValueDisplay
											:field="field"
											:value="valueOfCustomField(t.custom_fields, field.id)"
											:project-id="t.project_id"
										/>
									</td>
								</tr>
							</tbody>
						</table>
					</div>

					<AddTask
						v-if="canWrite"
						class="table-view__add-task d-print-none"
						:autofocus="false"
					/>

					<Pagination
						:total-pages="totalPages"
						:current-page="currentPage"
					/>
				</Card>

				<BulkEditBar
					v-if="selection.hasSelection.value"
					:selection="selection"
					:project-id="projectId"
				/>
			</div>
		</template>
	</ProjectWrapper>
</template>

<script setup lang="ts">
import {computed, ref, type ComponentPublicInstance, type Ref, watch} from 'vue'

import {useStorage} from '@vueuse/core'

import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import Done from '@/components/misc/Done.vue'
import User from '@/components/misc/User.vue'
import PriorityLabel from '@/components/tasks/partials/PriorityLabel.vue'
import Labels from '@/components/tasks/partials/Labels.vue'
import TaskGlanceTooltip from '@/components/tasks/partials/TaskGlanceTooltip.vue'
import DateTableCell from '@/components/tasks/partials/DateTableCell.vue'
import CommentCount from '@/components/tasks/partials/CommentCount.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import Sort from '@/components/tasks/partials/Sort.vue'
import FilterPopup from '@/components/project/partials/FilterPopup.vue'
import Pagination from '@/components/misc/Pagination.vue'
import Popup from '@/components/misc/Popup.vue'
import CustomFieldPicker from '@/components/custom-fields/CustomFieldPicker.vue'
import CustomFieldValueDisplay from '@/components/custom-fields/CustomFieldValueDisplay.vue'
import AddTask from '@/components/tasks/AddTask.vue'
import WorkflowStatusBadge from '@/components/workflow/WorkflowStatusBadge.vue'
import {useProjectWorkflow} from '@/composables/useProjectWorkflow'
import {statusBadgeOf} from '@/helpers/workflow'
import ApprovalMarker from '@/components/approvals/ApprovalMarker.vue'
import BulkEditBar from '@/components/tasks/partials/BulkEditBar.vue'

import type {SortBy} from '@/composables/useTaskList'
import {useTaskList} from '@/composables/useTaskList'
import type {TaskResponse} from '@/client/queries/tasks'
import type {ProjectView} from '@/client/generated'
import {useTableSort} from '@/composables/useTableSort'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'
import {getTaskIdentifier} from '@/helpers/task'
import { camelCase } from 'change-case'
import {isSavedFilterProject} from '@/client/queries/projects'
import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {PERMISSIONS as Permissions} from '@/constants/permissions'
import {useCustomFieldSelection} from '@/composables/useCustomFieldSelection'
import {
	customFieldSortKey,
	isSortableCustomFieldType,
	omitCustomSortKeys,
	parseCustomFieldSortKey,
	valueOfCustomField,
	withCustomFieldsExpand,
	withStatusExpand,
	withApprovalsExpand,
} from '@/helpers/customFieldDisplay'
import {useTaskSelection} from '@/composables/useTaskSelection'
import {useMatchingTasks} from '@/composables/useTasks'
import {eventToShortcutString} from '@/helpers/shortcut'

const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
	view: ProjectView,
}>()

const projectList = useProjects()
const {currentProject: project} = useCurrentProject()

const canWrite = computed(() => typeof project.value?.max_permission === 'number' &&
	project.value.max_permission > Permissions.READ &&
	project.value.id > 0 &&
	!project.value.is_archived)

const columnsTrigger = ref<ComponentPublicInstance | null>(null)
const columnsTriggerEl = computed<HTMLElement | null>(() => (columnsTrigger.value?.$el as HTMLElement) ?? null)

const ACTIVE_COLUMNS_DEFAULT = {
	index: true,
	done: true,
	project: false,
	title: true,
	priority: false,
	labels: true,
	assignees: true,
	dueDate: true,
	startDate: false,
	endDate: false,
	percentDone: false,
	created: false,
	updated: false,
	createdBy: false,
	doneAt: false,
	commentCount: false,
}

const SORT_BY_DEFAULT: SortBy = {
	index: 'desc',
}

const activeColumns = useStorage('tableViewColumns', {...ACTIVE_COLUMNS_DEFAULT})

// The status column is on by default in projects with a workflow and unavailable in the others.
// The choice is stored with the other columns once the user makes it.
const {hasWorkflow} = useProjectWorkflow(() => props.projectId)
const storedStatusColumn = computed(() => (activeColumns.value as {status?: boolean}).status)
const statusColumnShown = computed({
	get: () => storedStatusColumn.value ?? true,
	set: shown => { (activeColumns.value as {status?: boolean}).status = shown },
})
const showStatusColumn = computed(() => hasWorkflow.value && statusColumnShown.value)
const sortBy = useStorage<SortBy>('tableViewSortBy', {...SORT_BY_DEFAULT})

// Custom fields are optional columns, remembered per project. Their values are only requested
// when at least one of them is shown.
const {
	fields: customFields,
	selectedFields: customColumns,
	isSelected: isCustomColumnActive,
	setSelected: setCustomColumn,
} = useCustomFieldSelection('tableViewCustomColumns', () => props.projectId, () => props.projectId)

const taskList = useTaskList(
	() => props.projectId, 
	() => props.viewId, 
	// A custom field sort left in storage may belong to another project.
	omitCustomSortKeys(sortBy.value),
	() => withApprovalsExpand(withStatusExpand(
		withCustomFieldsExpand(['comment_count', 'is_unread'], customColumns.value.length > 0),
		showStatusColumn.value,
	), showStatusColumn.value),
	() => props.view,
)

const {
	params,
	totalPages,
	selector,
	currentPage,
	sortByParam,
} = taskList
const loading = useDelayedLoading(taskList.loading)
const tasks: Ref<TaskResponse[]> = taskList.tasks

watch(
	[() => activeColumns.value, () => customColumns.value, showStatusColumn],
	() => setActiveColumnsSortParam(),
	{deep: true},
)

const {sort, ariaSort} = useTableSort<keyof SortBy>(sortBy, setActiveColumnsSortParam)

function setActiveColumnsSortParam() {
	sortByParam.value = (Object.keys(sortBy.value) as (keyof SortBy)[])
		.filter(prop => {
			const customFieldId = parseCustomFieldSortKey(prop)
			if (customFieldId !== null) {
				return customColumns.value.some(field => field.id === customFieldId && isSortableCustomFieldType(field.type))
			}
			if (prop === 'status') {
				return showStatusColumn.value
			}
			return activeColumns.value[camelCase(prop) as keyof typeof activeColumns.value]
		})
		.reduce<SortBy>((obj, key) => {
			const order = sortBy.value[key]
			if (order) {
				obj[key] = order
			}
			return obj
		}, {})
}

const matching = useMatchingTasks(selector, () => canWrite.value && totalPages.value > 1)
const selection = useTaskSelection(computed(() => canWrite.value ? tasks.value : []), matching)

function toggleFocusedRow(id: number, e: KeyboardEvent) {
	if (e.target === e.currentTarget && ['KeyX', ' '].includes(eventToShortcutString(e))) {
		e.preventDefault()
		selection.toggle(id)
	}
}

// TODO: re-enable opening task detail in modal
// const router = useRouter()
const taskDetailRoutes = computed(() => Object.fromEntries(
	tasks.value.map(({id}) => ([
		id,
		{
			name: 'task.detail',
			params: {id},
			// state: { backdropView: router.currentRoute.value.fullPath },
		},
	])),
))
</script>

<style lang="scss" scoped>
.table {
	background: transparent;
	overflow-x: auto;
	overflow-y: hidden;

	tr[aria-selected="true"],
	&.is-hoverable tbody tr[aria-selected="true"]:hover {
		background-color: hsla(var(--primary-hsl), .15);
	}

	tr[aria-selected="true"] > td:first-child {
		// Not a box-shadow: Firefox paints a seam next to the cell with one.
		background: linear-gradient(var(--primary), var(--primary)) no-repeat left / 3px 100%;

		[dir="rtl"] & {
			background-position: right;
		}
	}

	// box-shadow, the global focus ring, does not paint on rows of a collapsed table.
	tbody tr[tabindex]:focus-visible {
		box-shadow: none;
		outline: 2px solid hsla(var(--primary-hsl), .5);
		outline-offset: -2px;
	}

	th {
		white-space: nowrap;
	}

	.user {
		margin: 0;
	}
}

.table-view__add-task {
	padding: 1rem;
}

.columns-filter {
	margin: 0;

	:deep(.card-content .content) {
		display: flex;
		flex-direction: column;
	}

	&__divider {
		margin-block: .5rem .25rem;
		padding-block-start: .5rem;
		border-block-start: 1px solid var(--grey-200);
		font-size: .75rem;
		font-weight: 600;
		text-transform: uppercase;
		color: var(--grey-500);
	}

}

.link-share-view .card {
	border: none;
	box-shadow: none;
}
</style>
