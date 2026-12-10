<script lang="ts">
	import { page } from '$app/state';
	import {
		TestInstanceFormEnum,
		type CourseUserDTO,
		type ListCourseUsersResponse,
		type TestInstanceCreateRequest,
		type TestInstanceCreateResponse,
	} from '$lib/api_types';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { API } from '$lib/services/api.svelte';
	import { tableConfig } from './schema.svelte';
	import { DataTable } from '$lib/components/ui/data-table';
	import * as Form from '$lib/components/ui/form';
	import { invalidateAll } from '$app/navigation';
	import { enumToOptions } from '$lib/utils';
	import { resolve } from '$app/paths';
	import { DataTableSearchParams } from '$lib/api_types_static';
	import { m } from '$lib/paraglide/messages';

	let {
		openState = $bindable(),
	}: {
		openState: boolean;
	} = $props();

	let rowItems: CourseUserDTO[] = $state([]);
	let rowCount: number = $state(0);

	let instanceForm = $state(TestInstanceFormEnum.OFFLINE);
	let creating = false;

	$effect(() => {
		const search =
			page.url.searchParams.get(tableConfig.searchParam) ??
			DataTableSearchParams.fromDataTable(tableConfig.initialState).toURL();

		API.request<null, ListCourseUsersResponse>(
			`/api/v2/courses/${page.params.courseId}/users`,
			{
				searchParams: {
					search,
				},
			},
			fetch,
		)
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
			clickEventHandler: async (id: number) => {
				// Ignore further clicks while a create request is in flight: a double click used
				// to send two requests and create the same student's instance twice.
				if (creating) return true;
				creating = true;
				await API.request<TestInstanceCreateRequest, TestInstanceCreateResponse>(
					`/api/v2/courses/${page.params.courseId}/tests/${page.params.itemId}/instances/${page.params.testId}/create`,
					{
						method: 'POST',
						body: {
							form: instanceForm,
							userId: id,
						},
					},
				)
					.then((res: TestInstanceCreateResponse) => {
						invalidateAll();
						console.log('Transfering 28');

						const url = resolve(
							`/app/[courseId]/tutor/courseitems/[itemId]/tests/[testId]/instances/[instanceId]`,
							{
								courseId: String(page.params.courseId),
								itemId: String(page.params.itemId),
								testId: String(page.params.testId),
								instanceId: String(res.instanceId),
							},
						);
						// Try opening a popup window
						if (!window.open(url, '_blank', 'width=800,height=600')) {
							if (!window.open(url, '_blank')) {
								window.location.href = url;
							}
						}
					})
					.catch(() => {})
					.finally(() => {
						creating = false;
					});
				return true;
			},
		};
	}
</script>

<Dialog.Content class="max-h-full w-300 overflow-scroll sm:max-h-[90%] sm:max-w-[90%]">
	<Dialog.Header>
		<Dialog.Title>{m.test_instance_create()}</Dialog.Title>
	</Dialog.Header>

	<Form.SingleSelect
		title={m.test_instance_form()}
		name="instanceForm"
		id="instandeForm"
		bind:value={instanceForm}
		options={enumToOptions(TestInstanceFormEnum, m.test_instance_form_enum)}
		error=""
	></Form.SingleSelect>

	<DataTable data={rowItems} {rowCount} {...tableConfig} />
</Dialog.Content>
