<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import Button from '$lib/components/ui/button/button.svelte';
	import type { CategoryListItemDTO } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { resolve } from '$app/paths';

	let { data, params } = $props();

	let rowItems: CategoryListItemDTO[] = $state([]);
	let rowCount: number = $state(0);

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
	<h1 class="mb-8 text-2xl">{m.management_category({ single: 'false' })}</h1>
	<div class="flex gap-2">
		<Button
			href={resolve('/app/[courseId]/tutor/categories/[id]', {
				...params,
				id: '0',
			})}>{m.category_add()}</Button
		>
	</div>
</div>
<DataTable data={rowItems} {rowCount} {...tableConfig} />
