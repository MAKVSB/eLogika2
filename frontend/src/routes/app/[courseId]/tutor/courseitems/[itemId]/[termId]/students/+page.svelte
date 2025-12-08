<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema';
	import type { JoinedStudentDTO } from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { API } from '$lib/services/api.svelte';
	import { DataTableSearchParams } from '$lib/api_types_static';
	import { Button } from '$lib/components/ui/button';
	import Loader from '$lib/components/ui/loader/loader.svelte';
	import { m } from '$lib/paraglide/messages';

	let rowItems: JoinedStudentDTO[] = $state([]);
	let rowCount: number = $state(0);
	let printRunning: boolean = $state(false);

	let { data } = $props();

	let showHistory = $state(data.showHistory);

	$effect(() => {
		data.students
			.then((res) => {
				rowItems = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});


	function print() {
		printRunning = true;
		const search =
			page.url.searchParams.get(tableConfig.searchParam) ??
			DataTableSearchParams.fromDataTable(tableConfig.initialState).toURL();

		API.request<any, Blob>(
			`/api/v2/courses/${page.params.courseId}/print/term/${page.params.termId}`,
			{
				method: 'POST',
				searchParams: {
					search
				}
			},
			fetch
		)
			.then((res) => {
				const url = URL.createObjectURL(res);
				window.open(url); // opens in new tab
			})
			.catch(() => {})
			.finally(() => {
				printRunning = false;
			});
	}
</script>

<div class="flex flex-col gap-8 m-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">Signed students</h1>
		<div class="flex gap-2">
			<!-- <Button href="{base}/app/{page.params.courseId}/tutor/questions/0">{m.quesstions_add()}</Button> -->
		</div>
	</div>
	<div class="flex flex-row justify-between">
		<Form.Checkbox
			title="Show history"
			name="showHistory"
			id="showHistory"
			bind:value={showHistory}
			error=""
			onclick={() => {
				const newUrl = new URL(page.url);
				if (page.url.searchParams.get('showHistory') == null) {
					newUrl.searchParams.set('showHistory', 'true');
				} else {
					newUrl.searchParams.delete('showHistory');
				}
				goto(newUrl, { replaceState: true });
			}}
		></Form.Checkbox>
	</div>
	<DataTable data={rowItems} {rowCount} {...tableConfig} />
	<div class="flex justify-end gap-4">
		<Button onclick={() => print()} disabled={printRunning}>
			{#if printRunning}
				<Loader></Loader>
			{/if}
			{m.term_print_signed_students()}
		</Button>
	</div>
</div>
