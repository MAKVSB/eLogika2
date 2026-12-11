<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import { type JoinedStudentDTO } from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { API } from '$lib/services/api.svelte';
	import { Button, buttonVariants } from '$lib/components/ui/button';
	import Loader from '$lib/components/ui/loader/loader.svelte';
	import { m } from '$lib/paraglide/messages';
	import SignoutMulti from './SignoutMulti.svelte';
	import AddUserDialog from './UserAddDialog/UserAddDialog.svelte';
	import * as Dialog from '$lib/components/ui/dialog';
	import CourseitemResultExport from '$lib/components/courseitem-result-export.svelte';

	let { data, params } = $props();

	let rowItems: JoinedStudentDTO[] = $state([]);
	let rowCount: number = $state(0);
	let printRunning: boolean = $state(false);

	let addStudentModalOpen = $state(false);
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

		API.request<null, Blob>(
			`/api/v2/courses/${params.courseId}/print/term/${params.termId}`,
			{
				method: 'POST',
			},
			fetch,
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

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">{m.term_signed_students()}</h1>
		<div class="flex gap-2"></div>
	</div>
	<div class="flex flex-col-reverse justify-between lg:flex-row">
		<div class="flex flex-col gap-4">
			<Form.Checkbox
				title={m.terms_show_history()}
				class="flex-row-reverse justify-end"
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
			<Button onclick={() => print()} disabled={printRunning}>
				{#if printRunning}
					<Loader></Loader>
				{/if}
				{m.term_print_signed_students()}
			</Button>
		</div>
		<div class="flex flex-col gap-4">
			<div class="justify-end text-right">
				<Dialog.Root bind:open={addStudentModalOpen}>
					<Dialog.Trigger class={buttonVariants({ variant: 'outline' })}
						>{m.class_student_add()}</Dialog.Trigger
					>
					{#if addStudentModalOpen}
						<AddUserDialog></AddUserDialog>
					{/if}
				</Dialog.Root>
			</div>

			<SignoutMulti
				courseId={params.courseId}
				itemId={params.itemId}
				termId={params.termId}
			></SignoutMulti>
		</div>
	</div>
	<DataTable data={rowItems} {rowCount} {...tableConfig} />

	{#await data.courseItems then courseItemTree}
		<CourseitemResultExport
			{courseItemTree}
			preselectItemID={params.itemId}
			termId={params.termId}
		></CourseitemResultExport>
	{/await}
</div>
