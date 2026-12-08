<script lang="ts">
	import {
		type CourseItemResultsDTO,
		type CourseItemSelectResultResponse,
		type StudentAttendanceDTO,
	} from '$lib/api_types';
	import { toast } from 'svelte-sonner';
	import { DataTable } from '$lib/components/ui/data-table';
	import { attendanceColumnIds, tableConfig, type ResultsRow } from './schema.svelte';
	import { invalidate } from '$app/navigation';
	import { API } from '$lib/services/api.svelte';
	import { m } from '$lib/paraglide/messages';
	import CourseitemResultExport from '$lib/components/courseitem-result-export.svelte';

	let { data, params } = $props();

	let results = $state<CourseItemResultsDTO[]>([]);
	let attendanceByUser = $state<Map<number, StudentAttendanceDTO> | null>(null);

	let rowItems = $derived<ResultsRow[]>(
		results.map((row) => ({
			...row,
			attendance: attendanceByUser?.get(row.id) ?? null,
		})),
	);
	let rowCount = $derived(results.length);

	// Totals are ignored, since evidence reports them even for students who attended nothing.
	let showAttendance = $derived(
		attendanceByUser !== null &&
			[...attendanceByUser.values()].some((a) => a.attendedLectures + a.attendedExercises > 0),
	);
	let columns = $derived(
		showAttendance
			? tableConfig.columns
			: tableConfig.columns.filter((c) => !attendanceColumnIds.includes(c.id ?? '')),
	);

	// Ignore responses superseded by a newer request (e.g. after invalidate).
	$effect(() => {
		let stale = false;
		data.results
			.then((res) => {
				if (!stale) results = res.data;
			})
			.catch((err) => {
				console.error(err);
				toast.error('Failed to load data');
			});
		return () => {
			stale = true;
		};
	});

	$effect(() => {
		let stale = false;
		data.attendance
			.then((res) => {
				if (!stale) attendanceByUser = new Map(res.data.map((a) => [a.userId, a.attendance]));
			})
			.catch((err) => {
				console.error(err);
				toast.error('Failed to load attendance');
				if (!stale) attendanceByUser = new Map();
			});
		return () => {
			stale = true;
		};
	});

	// Append button login
	const rowIndex = tableConfig.columns.find((a) => a.accessorKey == 'row_index');
	const actionsColumn = rowIndex?.expandable?.innerTableConfig?.columns.find(
		(a) => a.id == 'actions',
	);
	if (actionsColumn) {
		actionsColumn.meta = {
			...(actionsColumn.meta ?? {}),
			clickEventHandler: async (
				event: string,
				_: number,
				data: {
					courseItemId?: number;
					resultId?: number;
				},
			) => {
				switch (event) {
					case 'toggleSelect':
						if (!data.courseItemId || !data.resultId) {
							return;
						}
						API.request<null, CourseItemSelectResultResponse>(
							`/api/v2/courses/${params.courseId}/items/${data.courseItemId}/results/${data.resultId}`,
							{
								method: 'PUT',
							},
						).then(() => {
							invalidate((url) => {
								// Match /api/v2/courses/<anything>/items/<anything>/results
								return /^\/api\/v2\/courses\/[^/]+\/items\/[^/]+\/results$/.test(url.pathname);
							});
						});
				}
			},
		};
	}
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">{m.course_item_results()}</h1>
	</div>

	<DataTable data={rowItems} {rowCount} {...tableConfig} {columns}></DataTable>

	{#await data.courseItems then courseItemTree}
		<CourseitemResultExport {courseItemTree} preselectItemID={params.itemId}
		></CourseitemResultExport>
	{/await}
</div>
