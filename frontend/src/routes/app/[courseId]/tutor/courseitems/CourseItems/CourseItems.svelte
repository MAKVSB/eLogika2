<script lang="ts">
	import {
		StudyFormEnum,
		CourseItemTypeEnum,
		type CourseItemDTO,
		type CourseItemListResponse,
	} from '$lib/api_types';
	import Button from '$lib/components/ui/button/button.svelte';
	import { DataTable } from '$lib/components/ui/data-table';
	import { initialState, tableConfig } from './schema.svelte';
	import { m } from '$lib/paraglide/messages';
	import { page } from '$app/state';
	import { invalidateAll } from '$app/navigation';
	import { API } from '$lib/services/api.svelte';
	import { resolve } from '$app/paths';
	import { DataTableSearchParams } from '$lib/api_types_static';
	import { PressedKeys } from 'runed';

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let {
		mode,
		courseId,
		parentId,
		canGroup = false,
		isManagable = true,
	}: {
		mode: StudyFormEnum;
		parentId?: number;
		courseId: string;
		canGroup: boolean;
		isManagable?: boolean;
	} = $props();

	let data: CourseItemDTO[] = $state([]);
	let rowCount: number = $state(0);
	let searchParam = $derived('search' + mode);

	const actionsColumn = tableConfig.columns.find((c) => c.id == 'actions');
	if (actionsColumn) {
		actionsColumn.meta = {
			...(actionsColumn.meta ?? {}),
			clickEventHandler: async (event: string, id: number) => {
				switch (event) {
					case 'delete':
						if (!keys.has('Shift')) {
							if (!confirm('Course item will be deleted permanently.')) {
								return;
							}
						}
						API.request<null, Blob>(
							`/api/v2/courses/${page.params.courseId}/items/${id}`,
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
		const search =
			page.url.searchParams.get(searchParam) ??
			DataTableSearchParams.fromDataTable(initialState).toURL();

		API.request<null, CourseItemListResponse>(`/api/v2/courses/${page.params.courseId}/items`, {
			searchParams: {
				search,
				...(parentId
					? {
							parentId: String(parentId),
						}
					: {
							studyForm: mode,
							parentId: 'NULL',
						}),
			},
		})
			.then((res) => {
				data = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});
</script>

<div class="flex items-center gap-4">
	<h1 class="text-xl font-bold">
		{#if mode}
			{m.study_form_enum({ value: mode })}
		{:else}
			Group items
		{/if}
	</h1>
	<div class="flex-1"></div>
	{#if canGroup}
		<Button
			href={resolve(
				`/app/[courseId]/tutor/courseitems/[itemId]?studyForm=${mode}&type=${CourseItemTypeEnum.GROUP}${parentId ? `&parentId=${parentId}` : ''}`,
				{
					courseId: courseId,
					itemId: '0',
				},
			)}
			disabled={!isManagable}
		>
			{m.course_add_group()}
		</Button>
	{/if}
	<Button
		href={resolve(
			`/app/[courseId]/tutor/courseitems/[itemId]?studyForm=${mode}&type=${CourseItemTypeEnum.ACTIVITY}${parentId ? `&parentId=${parentId}` : ''}`,
			{
				courseId: courseId,
				itemId: '0',
			},
		)}
		disabled={!isManagable}
	>
		{m.course_add_activity()}
	</Button>
	<Button
		href={resolve(
			`/app/[courseId]/tutor/courseitems/[itemId]?studyForm=${mode}&type=${CourseItemTypeEnum.TEST}${parentId ? `&parentId=${parentId}` : ''}`,
			{
				courseId: courseId,
				itemId: '0',
			},
		)}
		disabled={!isManagable}
	>
		{m.course_add_test()}
	</Button>
</div>

<DataTable {data} {rowCount} {initialState} {searchParam} {...tableConfig} />
