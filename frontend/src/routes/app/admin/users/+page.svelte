<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import Button from '$lib/components/ui/button/button.svelte';
	import type { UserListItemDTO } from '$lib/api_types';
	import { resolve } from '$app/paths';
	import { m } from '$lib/paraglide/messages';

	let { data } = $props();

	$effect(() => {
		data.users
			.then((res) => {
				rowItems = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});

	let rowItems: UserListItemDTO[] = $state([]);
	let rowCount: number = $state(0);
</script>

<div class="flex flex-row justify-between">
	<h1 class="mb-8 text-2xl">{m.management_user({ single: 'false' })}</h1>
	<div class="flex gap-2">
		<Button href={resolve('/app/admin/users/[id]', { id: '0' })}>{m.user_add()}</Button>
	</div>
</div>
<DataTable data={rowItems} {rowCount} {...tableConfig} />
