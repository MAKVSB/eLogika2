<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema';
	import { API } from '$lib/services/api.svelte';
	import {
		PrintOrderingEnum,
		type PrintTestRequest,
		type TestEvaluationRequest,
		type TestEvaluationResponse,
		type TestInstanceListItemDTO
	} from '$lib/api_types';
	import { page } from '$app/state';
	import Button, { buttonVariants } from '$lib/components/ui/button/button.svelte';
	import { toast } from 'svelte-sonner';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import CreateInstanceDialog from './CreateInstanceDialog/CreateInstanceDialog.svelte';
	import { invalidateAll } from '$app/navigation';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { Label } from '$lib/components/ui/label';
	import { m } from '$lib/paraglide/messages';
	import { enumToOptions } from '$lib/utils';
	import * as Form from '$lib/components/ui/form/';
	import { PressedKeys } from 'runed';

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let rowItems: TestInstanceListItemDTO[] = $state([]);
	let rowCount: number = $state(0);

	let { data } = $props();

	let dialogOpen = $state(false);
	let printAnswerSheets = $state(true);
	let separateAnswerSheets = $state(false);
	let printOrder = $state(PrintOrderingEnum.ALPHABET);

	$effect(() => {
		data.tests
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
					case 'print':
						API.request<PrintTestRequest, Blob>(
							`/api/v2/courses/${page.params.courseId}/print/tests`,
							{
								method: 'POST',
								body: {
									courseItemId: Number(page.params.itemId),
									printAnswerSheets: printAnswerSheets,
									separateAnswerSheets: separateAnswerSheets,
									testId: Number(page.params.testId),
									instanceId: id,
									order: printOrder
								}
							},
							fetch
						)
							.then((res) => {
								const url = URL.createObjectURL(res);
								window.open(url); // opens in new tab
							})
							.catch(() => {});
						break;
					case 'reevaluate':
						API.request<TestEvaluationRequest, TestEvaluationResponse>(
							`/api/v2/courses/${page.params.courseId}/tests/evaluate`,
							{
								method: 'POST',
								body: {
									courseItemId: Number(page.params.itemId),
									testId: Number(page.params.testId),
									instanceId: id
								}
							},
							fetch
						)
							.then((res) => {
								if (res.success) {
									toast.success(m.toast_success_testreevaluation());
								}
								invalidateAll();
							})
							.catch((err) => {
								console.log(err);
							});
						break;
					case 'delete':
						if (!keys.has('Shift')) {
							if (!confirm(m.test_instance_delete_confirm())) {
								return;
							}
						}
						API.request<any, Blob>(
							`/api/v2/courses/${page.params.courseId}/tests/${page.params.itemId}/instance/${id}`,
							{
								method: 'DELETE'
							},
							fetch
						)
							.then((res) => {
								invalidateAll();
							})
							.catch(() => {});
						break;
				}

				return true;
			}
		};
	}

	function print() {
		API.request<PrintTestRequest, Blob>(
			`/api/v2/courses/${page.params.courseId}/print/tests`,
			{
				method: 'POST',
				body: {
					courseItemId: Number(page.params.itemId),
					printAnswerSheets: printAnswerSheets,
					separateAnswerSheets: separateAnswerSheets,
					testId: Number(page.params.testId),
					order: printOrder
				}
			},
			fetch
		)
			.then((res) => {
				const url = URL.createObjectURL(res);
				window.open(url); // opens in new tab
			})
			.catch(() => {});
	}

	function reevaluate() {
		API.request<TestEvaluationRequest, TestEvaluationResponse>(
			`/api/v2/courses/${page.params.courseId}/tests/evaluate`,
			{
				method: 'POST',
				body: {
					testId: Number(page.params.testId),
					courseItemId: Number(page.params.itemId)
				}
			},
			fetch
		)
			.then((res) => {
				if (res.success) {
					toast.success(m.toast_success_testreevaluation());
				}
				invalidateAll();
			})
			.catch((err) => {
				console.log(err);
			});
	}
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">{m.management_testinstance({ single: 'false' })}</h1>
		<Dialog.Root bind:open={dialogOpen}>
			<Dialog.Trigger class={buttonVariants({ variant: 'default' })}>
				{m.test_instance_create()}
			</Dialog.Trigger>
			{#if dialogOpen}
				<CreateInstanceDialog bind:openState={dialogOpen}></CreateInstanceDialog>
			{/if}
		</Dialog.Root>
	</div>
	<DataTable data={rowItems} {rowCount} {...tableConfig} />
	<div class="flex justify-end gap-4">
		<Button onclick={() => reevaluate()}>{m.test_reevaluate({ type: 'multi' })}</Button>
		<Button onclick={() => print()}>{m.print_test({ type: 'multi' })}</Button>
	</div>
	<div class="flex flex-col items-end gap-4">
		<h3 class="text-xl">{m.test_print_settings()}</h3>
		<div class="flex gap-2">
			<Label for="printAnswerSheets">{m.print_test_printanswersheets()}</Label>
			<Checkbox
				class="h-9 w-9 rounded-md"
				id="printAnswerSheets"
				bind:checked={printAnswerSheets}
			/>
		</div>
		<div class="flex gap-2">
			<Label for="separateAnswerSheets">{m.print_test_separateanswersheets()}</Label>
			<Checkbox
				class="h-9 w-9 rounded-md"
				id="separateAnswerSheets"
				bind:checked={separateAnswerSheets}
			/>
		</div>
		<div class="flex gap-2">
			<Label for="printOrder">{m.print_test_ordering()}</Label>
			<Form.SingleSelect
				id="printOrder"
				name="printOrder"
				bind:value={printOrder}
				options={enumToOptions(PrintOrderingEnum, m.print_order_enum)}
				error=""
			></Form.SingleSelect>
		</div>
	</div>
</div>
