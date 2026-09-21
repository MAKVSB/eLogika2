<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import { API } from '$lib/services/api.svelte';
	import {
		CourseUserRoleEnum,
		type ClassImportClassesResponse,
		type ClassListItemDTO,
		type ImportClassesRequest,
	} from '$lib/api_types';
	import Button from '$lib/components/ui/button/button.svelte';
	import { m } from '$lib/paraglide/messages';
	import GlobalState from '$lib/shared.svelte';
	import { invalidate, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import Loader from '$lib/components/ui/loader/loader.svelte';
	import { PressedKeys } from 'runed';

	let { data, params } = $props();

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let rowItems: ClassListItemDTO[] = $state([]);
	let rowCount: number = $state(0);

	let importRunning = $state(false);

	const actionsColumn = tableConfig.columns.find((c) => c.id == 'actions');
	if (actionsColumn) {
		actionsColumn.meta = {
			...(actionsColumn.meta ?? {}),
			clickEventHandler: async (event: string, id: number) => {
				switch (event) {
					case 'delete':
						if (!keys.has('Shift')) {
							if (!confirm(m.class_delete_confirm())) {
								return;
							}
						}
						API.request<null, Blob>(
							`/api/v2/courses/${params.courseId}/classes/${id}`,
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

	const importClasses = async () => {
		importRunning = true;
		await API.request<ImportClassesRequest, ClassImportClassesResponse>(
			`api/v2/courses/${params.courseId}/classes/import`,
			{
				method: 'POST',
				body: {
					force: true,
				},
			},
		)
			.then(() => {
				invalidate((url) => {
					return url.href.endsWith(`/api/v2/courses/${params.courseId}/classes`);
				});
				toast.success(m.toast_success_import());
			})
			.catch(() => {})
			.finally(() => {
				importRunning = false;
			});

		return true;
	};
</script>

<div class="flex flex-row justify-between">
	<h1 class="mb-8 text-2xl">{m.management_class({ single: 'false' })}</h1>
	<div class="flex gap-2">
		{#if GlobalState.activeRole && [CourseUserRoleEnum.ADMIN, CourseUserRoleEnum.GARANT].includes(GlobalState.activeRole)}
			<Button onclick={() => importClasses()} disabled={importRunning}>
				{#if importRunning}
					<Loader></Loader>
				{/if}
				{m.class_import_btn()}
			</Button>
			<Button
				href={resolve('/app/[courseId]/tutor/classes/[classId]', {
					...params,
					classId: '0',
				})}>{m.class_add()}</Button
			>
		{/if}
	</div>
</div>
<DataTable data={rowItems} {rowCount} {...tableConfig} />
