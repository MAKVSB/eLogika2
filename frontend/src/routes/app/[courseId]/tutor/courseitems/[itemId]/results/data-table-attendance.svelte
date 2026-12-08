<script lang="ts">
	import type { StudentAttendanceDTO } from '$lib/api_types';
	import { attendanceMeetsRequirement, attendancePercent } from '$lib/attendance';

	let {
		attendance,
		kind,
	}: {
		// null = not available for this student
		attendance: StudentAttendanceDTO | null;
		kind: 'lectures' | 'exercises';
	} = $props();

	const values = $derived.by(() => {
		if (!attendance) return null;
		return kind === 'lectures'
			? {
					attended: attendance.attendedLectures,
					total: attendance.totalLectures,
					required: attendance.requiredLectures,
				}
			: {
					attended: attendance.attendedExercises,
					total: attendance.totalExercises,
					required: attendance.requiredExercises,
				};
	});

	const meetsRequirement = $derived(
		values && attendanceMeetsRequirement(values.attended, values.total, values.required),
	);
</script>

{#if values === null}
	<span class="text-muted-foreground">-</span>
{:else}
	<span
		class={meetsRequirement === null ? '' : meetsRequirement ? 'text-green-500' : 'text-red-500'}
	>
		{values.attended}/{values.total} ({attendancePercent(values.attended, values.total)}%)
	</span>
{/if}
