<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import { API } from '$lib/services/api.svelte';
	import Button from '$lib/components/ui/button/button.svelte';
	import type { TemplateListItemDTO } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { invalidateAll } from '$app/navigation';
	import { PressedKeys } from 'runed';
	import { resolve } from '$app/paths';

	let { data, params } = $props();

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let rowItems: TemplateListItemDTO[] = $state([]);
	let rowCount: number = $state(0);

	const actionsColumn = tableConfig.columns.find((c) => c.id == 'actions');
	if (actionsColumn) {
		actionsColumn.meta = {
			...(actionsColumn.meta ?? {}),
			clickEventHandler: async (event: string, id: number) => {
				switch (event) {
					case 'delete':
						if (!keys.has('Shift')) {
							if (!confirm(m.template_delete_confirm())) {
								return;
							}
						}
						API.request<null, null>(
							`/api/v2/courses/${params.courseId}/templates/${id}`,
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

	$effect(() => {
		data.data
			.then((res) => {
				rowItems = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});
</script>

<div class="flex flex-row justify-between">
	<h1 class="mb-8 text-2xl">{m.management_template({ single: 'false' })}</h1>
	<div class="flex gap-2">
		<Button
			href={resolve('/app/[courseId]/tutor/templates/[id]', {
				...params,
				id: '0',
			})}>{m.template_add()}</Button
		>
	</div>
</div>
<DataTable data={rowItems} {rowCount} {...tableConfig} />
