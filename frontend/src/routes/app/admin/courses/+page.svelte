<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import Button from '$lib/components/ui/button/button.svelte';
	import type { CourseListItemDTO } from '$lib/api_types';
	import { resolve } from '$app/paths';
	import { m } from '$lib/paraglide/messages';
	import { PressedKeys } from 'runed';
	import { API } from '$lib/services/api.svelte';
	import { invalidateAll } from '$app/navigation';

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let { data } = $props();

	$effect(() => {
		data.courses
			.then((res) => {
				rowItems = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});

	let rowItems: CourseListItemDTO[] = $state([]);
	let rowCount: number = $state(0);

	const actionsColumn = tableConfig.columns.find((c) => c.id == 'actions');
	if (actionsColumn) {
		actionsColumn.meta = {
			...(actionsColumn.meta ?? {}),
			clickEventHandler: async (event: string, id: number) => {
				switch (event) {
					case 'delete':
						if (!keys.has('Shift')) {
							if (!confirm(m.course_delete_confirm())) {
								return;
							}
						}
						API.request<null, Blob>(
							`/api/v2/courses/${id}`,
							{
								method: 'DELETE',
							},
							fetch,
						)
							.then(async () => {
								await API.refreshAccessToken();
								await invalidateAll();
							})
							.catch(() => {});
						console.log('called delete');
						break;
				}

				return true;
			},
		};
	}
</script>

<div class="flex flex-row justify-between">
	<h1 class="mb-8 text-2xl">{m.management_course({ single: 'false' })}</h1>
	<div class="flex gap-2">
		<Button href={resolve('/app/admin/courses/[courseId]', { courseId: '0' })}>
			{m.course_add()}
		</Button>
	</div>
</div>
<DataTable data={rowItems} {rowCount} {...tableConfig} />
