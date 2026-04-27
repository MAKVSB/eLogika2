<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import { page } from '$app/state';
	import Button from '$lib/components/ui/button/button.svelte';
	import type { EmailMessageDTO } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { base } from '$app/paths';

	let rowItems: EmailMessageDTO[] = $state([]);
	let rowCount: number = $state(0);

	let { data } = $props();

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
	<h1 class="mb-8 text-2xl">{m.management_emailmessage({ single: 'false' })}</h1>
	<div class="flex gap-2">
		<Button href="{base}/app/{page.params.courseId}/tutor/emails/0">{m.email_send()}</Button>
	</div>
</div>
<DataTable data={rowItems} {rowCount} {...tableConfig} />
