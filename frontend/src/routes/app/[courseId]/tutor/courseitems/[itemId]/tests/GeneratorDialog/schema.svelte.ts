import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import { type JoinedStudentDTO } from '$lib/api_types';
import { FilterTypeEnum } from '$lib/components/ui/data-table/filter';
import { m } from '$lib/paraglide/messages';
import { Checkbox } from '$lib/components/ui/checkbox';
import DataTableDate from '$lib/components/ui/data-table/data-table-date.svelte';
import type { InitialTableState } from '@tanstack/table-core';
import { DataTableActionMode } from '$lib/components/ui/data-table/data-table-component.svelte';
import { displayUserName } from '$lib/utils';

export const searchParam = 'generateTestSearch';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30,
	},
};

export const columns: ColDef<JoinedStudentDTO>[] = $state([
	{
		accessorKey: 'row_index',
		header: 'ID',
		columnName: 'ID',
		cell: ({ row, table }) => {
			return (
				table.getState().pagination.pageIndex * table.getState().pagination.pageSize +
				table.getRowModel().rows.findIndex((r) => r.id === row.id) +
				1
			);
		},
		enableHiding: false,
		size: 0,
	},
	{
		id: 'select',
		columnName: 'select',
		header: ({ table }) =>
			renderComponent(Checkbox, {
				checked: table.getIsAllPageRowsSelected(),
				indeterminate: table.getIsSomePageRowsSelected() && !table.getIsAllPageRowsSelected(),
				onCheckedChange: (value: boolean) => table.toggleAllPageRowsSelected(!!value),
				'aria-label': m.select_all(),
			}),
		cell: ({ row }) =>
			renderComponent(Checkbox, {
				checked: row.getIsSelected(),
				onCheckedChange: (value: boolean) => row.toggleSelected(!!value),
				'aria-label': m.select_row(),
			}),
		enableSorting: false,
		enableHiding: false,
	},
	{
		accessorKey: 'username',
		columnName: m.user_username(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.user_username(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		filter: {
			type: FilterTypeEnum.STRING,
		},
	},
	{
		accessorKey: 'familyName',
		columnName: m.user_full_name(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.user_full_name(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		cell: ({ row }) => {
			return displayUserName(row.original, true);
		},
		filter: {
			type: FilterTypeEnum.STRING,
		},
	},
	{
		accessorKey: 'email',
		columnName: m.user_email(),
		header: m.user_email(),
	},
	{
		accessorKey: 'createdAt',
		columnName: m.course_item_term_user_signedinat(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.course_item_term_user_signedinat(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		cell: ({ row }) => {
			return renderComponent(DataTableDate, {
				dateTime: row.original.createdAt,
			});
		},
	},
]);

export const tableConfig: TableConfig = $state({
	columns,
	initialState,
	searchParam,
	paginationMode: DataTableActionMode.BACKEND,
	sortingMode: DataTableActionMode.FRONTEND,
	filterMode: DataTableActionMode.FRONTEND,
	columnHidingSave: 'listing_test_generator',
});
