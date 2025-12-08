<script lang="ts">
	import { type CourseItemResultsDTO } from '$lib/api_types';
	import { toast } from 'svelte-sonner';
	import { DataTable } from '$lib/components/ui/data-table';
	import { tableConfig } from './schema.svelte';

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
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">Course item results:</h1>
	</div>

	<DataTable data={rowItems} {rowCount} {...tableConfig}></DataTable>
</div>
