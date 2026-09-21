<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import { API } from '$lib/services/api.svelte';
	import { invalidateAll } from '$app/navigation';
	import Button from '$lib/components/ui/button/button.svelte';
	import type { TermDTO } from '$lib/api_types';
	import { resolve } from '$app/paths';
	import { m } from '$lib/paraglide/messages';
	import { PressedKeys } from 'runed';

	let { data, params } = $props();

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let rowItems: TermDTO[] = $state([]);
	let rowCount: number = $state(0);

	$effect(() => {
		data.terms
			.then((res) => {
				rowItems = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});

	const actionsColumn = tableConfig.columns.find((c) => c.id == 'actions');
	if (actionsColumn) {
		actionsColumn.meta = {
			...(actionsColumn.meta ?? {}),
			clickEventHandler: async (event: string, id: number) => {
				switch (event) {
					case 'delete':
						if (!keys.has('Shift')) {
							if (!confirm(m.term_delete_confirm())) {
								return;
							}
						}
						API.request<null, null>(
							`/api/v2/courses/${params.courseId}/items/${params.itemId}/terms/${id}`,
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

<div>
	<div class="flex flex-row justify-between">
		<h1 class="mb-8 text-2xl">{m.management_term({ single: 'false' })}</h1>
		<div class="flex gap-2">
			<Button
				href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/terms/[termId]', {
					...params,
					termId: '0',
				})}
			>
				{m.term_add()}
			</Button>
		</div>
	</div>
	<DataTable data={rowItems} {rowCount} {...tableConfig} />
	<p>* {m.management_term_opacity()}</p>
</div>
