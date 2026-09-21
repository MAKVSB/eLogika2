import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import DataTableActions from './data-table-actions.svelte';
import { FilterTypeEnum } from '$lib/components/ui/data-table/filter';
import type { CategoryListItemDTO } from '$lib/api_types';
import { m } from '$lib/paraglide/messages';
import type { InitialTableState } from '@tanstack/table-core';

export const searchParam = 'search';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30,
	},
};

export const columns: ColDef<CategoryListItemDTO>[] = $state([
	{
		accessorKey: 'row_index',
		header: 'ID',
		columnName: 'ID',
		cell: ({ row, table }) => {
			return (
				table.getState().pagination.pageIndex * table.getState().pagination.pageSize + row.index + 1
			);
		},
		enableHiding: false,
		size: 0,
	},
	// {
	// 	id: 'select',
	// 	header: ({ table }) =>
	// 		renderComponent(Checkbox, {
	// 			checked: table.getIsAllPageRowsSelected(),
	// 			indeterminate: table.getIsSomePageRowsSelected() && !table.getIsAllPageRowsSelected(),
	// 			onCheckedChange: (value: boolean) => table.toggleAllPageRowsSelected(!!value),
	// 			'aria-label': m.select_all()
	// 		}),
	// 	cell: ({ row }) =>
	// 		renderComponent(Checkbox, {
	// 			checked: row.getIsSelected(),
	// 			onCheckedChange: (value: boolean) => row.toggleSelected(!!value),
	// 			'aria-label': m.select_row()
	// 		}),
	// 	enableSorting: false,
	// 	enableHiding: false
	// },
	{
		accessorKey: 'name',
		columnName: m.category_name(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.category_name(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		filter: {
			type: FilterTypeEnum.STRING,
		},
	},
	{
		accessorKey: 'chapterId',
		columnName: m.category_chapter(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.category_chapter(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		cell: ({ row }) => {
			return row.original.chapterName;
		},
	},
	{
		accessorKey: 'stepsCount',
		columnName: m.category_steps_count(),
		header: m.category_steps_count(),
	},
	{
		header: m.actions(),
		columnName: m.actions(),
		cell: ({ row }) => {
			return renderComponent(DataTableActions, {
				id: row.original.id,
			});
		},
		enableHiding: false,
		id: 'actions',
	},
]);

export const tableConfig: TableConfig = $state({
	columns,
	initialState,
	searchParam,
	columnHidingSave: 'listing_categories',
});
