// Calm interface (fork): colours for ordinal chart groups. Priority is a scale,
// not a set of categories, so it gets one ramp that ends in the two signal
// colours instead of a rainbow: low to high in greys, urgent amber, do now red.
// Groups that are not ordinal keep the categorical palette.

export const PRIORITY_RAMP: Record<string, string> = {
	'priority.0': 'var(--grey-200)',
	'priority.1': 'var(--grey-300)',
	'priority.2': 'var(--grey-400)',
	'priority.3': 'var(--grey-600)',
	'priority.4': 'var(--calm-warning, var(--warning-dark))',
	'priority.5': 'var(--danger)',
}

interface GroupLike {
	label_code?: string
	other?: boolean
	none?: boolean
}

// The ramp colour for every group when the groups are priorities (apart from
// the folded "other" and the empty "none" group), else null.
export function calmOrdinalColors(groups: GroupLike[], neutral: string): string[] | null {
	const valued = groups.filter(g => !g.other && !g.none)
	if (valued.length === 0 || !valued.every(g => g.label_code && g.label_code in PRIORITY_RAMP)) {
		return null
	}
	return groups.map(g => (g.other || g.none) ? neutral : PRIORITY_RAMP[g.label_code!]!)
}
