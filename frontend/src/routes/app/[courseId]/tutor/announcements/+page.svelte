<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { columns, tableConfig } from './schema.svelte';
	import { API } from '$lib/services/api.svelte';
	import type { AnnouncementDeleteResponse, AnnouncementListItemDTO } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { invalidateAll } from '$app/navigation';
	import { Button } from '$lib/components/ui/button';
	import { resolve } from '$app/paths';
	import { PressedKeys } from 'runed';

	let { data, params } = $props();

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let rowItems: AnnouncementListItemDTO[] = $state([]);
	let rowCount: number = $state(0);

	$effect(() => {
		data.data
			.then((res) => {
				rowItems = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});

	const actionsColumn = columns.find((c) => c.id == 'actions');
	if (actionsColumn) {
		actionsColumn.meta = {
			...(actionsColumn.meta ?? {}),
			clickEventHandler: async (event: string, id: number) => {
				switch (event) {
					case 'delete':
						if (!keys.has('Shift')) {
							if (!confirm(m.announcement_delete_confirm())) {
								return;
							}
						}
						API.request<null, AnnouncementDeleteResponse>(
							`/api/v2/courses/${params.courseId}/announcements/${id}`,
							{
								method: 'DELETE',
							},
							fetch,
						)
							.then(() => {
								invalidateAll();
							})
							.catch(() => {});
						break;
				}

				return true;
			},
		};
	}
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">{m.announcements()}</h1>
		<Button
			href={resolve('/app/[courseId]/tutor/announcements/[id]', {
				...params,
				id: '0',
			})}
		>
			{m.announcement_add()}
		</Button>
	</div>
	<div>
		<DataTable data={rowItems} {rowCount} {...tableConfig} />
	</div>
</div>
