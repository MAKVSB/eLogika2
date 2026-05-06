<script lang="ts">
	import { type CourseItemResultsDTO, type CourseItemSelectResultResponse } from '$lib/api_types';
	import { toast } from 'svelte-sonner';
	import { DataTable } from '$lib/components/ui/data-table';
	import { tableConfig } from './schema.svelte';
	import { invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import { API } from '$lib/services/api.svelte';
	import { m } from '$lib/paraglide/messages';
	import CourseitemResultExport from '$lib/components/courseitem-result-export.svelte';

	let rowItems = $state<CourseItemResultsDTO[]>([]);
	let rowCount = $state(0);

	let { data } = $props();
	$effect(() => {
		if (data.results) {
			data.results
				.then((data) => {
					rowItems = data.data;
					rowCount = data.data.length;
				})
				.catch((err) => {
					console.error(err);
					toast.error('Failed to load data');
				});
		}
	});

	// Append button login
	const rowIndex = tableConfig.columns.find((a) => a.accessorKey == 'row_index');
	const actionsColumn = rowIndex?.expandable?.innerTableConfig?.columns.find(
		(a) => a.id == 'actions'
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
				}
			) => {
				switch (event) {
					case 'toggleSelect':
						if (!data.courseItemId || !data.resultId) {
							return;
						}
						API.request<null, CourseItemSelectResultResponse>(
							`/api/v2/courses/${page.params.courseId}/items/${data.courseItemId}/results/${data.resultId}`,
							{
								method: 'PUT'
							}
						).then(() => {
							invalidate((url) => {
								// Match /api/v2/courses/<anything>/items/<anything>/results
								return /^\/api\/v2\/courses\/[^/]+\/items\/[^/]+\/results$/.test(url.pathname);
							});
						});
				}
			}
		};
	}
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">{m.course_item_results()}</h1>
	</div>

	<DataTable data={rowItems} {rowCount} {...tableConfig}></DataTable>

	{#await data.courseItems then courseItemTree}
		<CourseitemResultExport {courseItemTree} preselectItemID={page.params.itemId}
		></CourseitemResultExport>
	{/await}
</div>
