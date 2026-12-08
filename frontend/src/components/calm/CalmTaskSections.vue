<script setup lang="ts">
// Calm interface (fork): the task list of the overview and of upcoming, in
// sections. Overview: overdue, today, next 7 days, later, no date. Upcoming:
// overdue, then one section per day. DESIGN.md § Calm interface.
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import type {Task as ITask} from '@/client/generated'
import SingleTaskInProject from '@/components/tasks/partials/SingleTaskInProject.vue'
import {useGlobalNow} from '@/composables/useGlobalNow'
import {useProjects} from '@/composables/useProjects'
import {PERMISSIONS} from '@/constants/permissions'
import {formatDate} from '@/helpers/time/formatDate'
import {bucketSections, daySections, type TaskSection} from '@/helpers/calm/taskSections'

const props = defineProps<{
	tasks: ITask[],
	mode: 'buckets' | 'days',
}>()

const emit = defineEmits<{
	taskUpdated: []
}>()

const {t} = useI18n({useScope: 'global'})
const {now} = useGlobalNow()
const projectList = useProjects()

const sections = computed<TaskSection<ITask>[]>(() => props.mode === 'buckets'
	? bucketSections(props.tasks, now.value)
	: daySections(props.tasks, now.value))

function sectionTitle(section: TaskSection<ITask>): string {
	if (section.day) {
		const today = new Date(now.value.getFullYear(), now.value.getMonth(), now.value.getDate())
		const diff = Math.round((section.day.getTime() - today.getTime()) / 86_400_000)
		if (diff === 0) {
			return t('calm.sections.today')
		}
		if (diff === 1) {
			return t('calm.sections.tomorrow')
		}
		return formatDate(section.day, 'dddd, D MMMM')
	}
	return t(`calm.sections.${section.key}`)
}

function canMarkAsDone(task: ITask): boolean {
	return (projectList.projects[task.project_id ?? 0]?.max_permission ?? 0) > PERMISSIONS.READ
}
</script>

<template>
	<div class="calm-sections">
		<section
			v-for="section in sections"
			:key="section.key"
			class="calm-section"
			:class="`is-${section.key}`"
		>
			<h3 class="calm-section__title">
				{{ sectionTitle(section) }}
				<span class="calm-section__count">{{ section.tasks.length }}</span>
			</h3>
			<ul class="calm-section__tasks">
				<li
					v-for="task in section.tasks"
					:key="task.id"
				>
					<SingleTaskInProject
						:show-project="true"
						:the-task="task"
						:can-mark-as-done="canMarkAsDone(task)"
						@taskUpdated="emit('taskUpdated')"
					/>
				</li>
			</ul>
		</section>
	</div>
</template>

<style lang="scss" scoped>
.calm-section {
	margin-block-end: 1.5rem;

	&__title {
		display: flex;
		align-items: baseline;
		gap: .5rem;
		margin-block-end: .25rem;
		font-size: .875rem;
		color: var(--grey-700);
	}

	&.is-overdue &__title {
		color: var(--danger);
	}

	&.is-today &__title {
		color: var(--calm-warning, var(--warning-dark));
	}

	&__count {
		font-weight: 400;
		color: var(--grey-500);
	}

	&__tasks {
		list-style: none;
		margin: 0;
		padding: 0 .5rem;
		background: var(--white);
		border-radius: 8px;
		box-shadow: 0 0 0 1px var(--grey-200);
	}
}
</style>
