<script setup lang="ts">
// Calm interface (fork): on the overview, a single line that says how many
// approval requests wait for the user, above everything else.
import {computed} from 'vue'
import {useQuery} from '@tanstack/vue-query'

import {approvalCountQuery} from '@/client/queries/approvals'
import {useCalmEnabled} from '@/composables/useCalmUi'
import {useAuthStore} from '@/stores/auth'

const authStore = useAuthStore()
const calmUi = useCalmEnabled()
const result = useQuery(computed(() => ({
	...approvalCountQuery(authStore.info?.id ?? 0),
	enabled: calmUi.value && !authStore.isLinkShareAuth && (authStore.info?.id ?? 0) > 0,
})))
const count = computed(() => result.data.value ?? 0)
</script>

<template>
	<RouterLink
		v-if="calmUi && count > 0"
		:to="{name: 'approvals.index'}"
		class="calm-approvals-hint"
	>
		<span class="calm-approvals-hint__count">{{ count }}</span>
		{{ $t('calm.sections.approvals', {count}, count) }}
		<span aria-hidden="true">→</span>
	</RouterLink>
</template>

<style lang="scss" scoped>
.calm-approvals-hint {
	display: flex;
	align-items: center;
	gap: .5rem;
	margin-block: 1rem;
	padding: .75rem 1rem;
	border-radius: 8px;
	background: var(--white);
	box-shadow: 0 0 0 1px var(--grey-200), inset 3px 0 0 var(--calm-warning, var(--warning-dark));

	[dir='rtl'] & {
		box-shadow: 0 0 0 1px var(--grey-200), inset -3px 0 0 var(--calm-warning, var(--warning-dark));
	}
	color: var(--grey-900);
	font-weight: 500;

	&:hover {
		color: var(--primary);
	}

	&__count {
		font-weight: 700;
		color: var(--calm-warning, var(--warning-dark));
	}
}
</style>
