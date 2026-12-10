import {
	renderComponent,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import DataTableActions from './data-table-actions.svelte';
import type { ActivityListItemDTO } from '$lib/api_types';
import { FilterTypeEnum, type Filter } from '$lib/components/ui/data-table/filter';
import { m } from '$lib/paraglide/messages';
import { displayUserName, formatPoints } from '$lib/utils';
import type { InitialTableState } from '@tanstack/table-core';
import DataTableDate from '$lib/components/ui/data-table/data-table-date.svelte';

export const searchParam = 'search';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30,
	},
};

export const filters: Filter[] = $state([
	{
		type: FilterTypeEnum.SELECT,
		accessorKey: 'termId',
		values: [], //Fill from page
		placeholder: m.filter_term(),
		emptyValue: m.no_filter(),
	},
]);

export const columns: ColDef<ActivityListItemDTO>[] = $state([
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
		accessorKey: 'createdAt',
		columnName: m.created_at(),
		header: m.created_at(),
		cell: ({ row }) =>
			renderComponent(DataTableDate, {
				dateTime: row.original.createdAt,
			}),
	},
	{
		accessorKey: 'updatedAt',
		columnName: m.updated_at(),
		header: m.updated_at(),
		cell: ({ row }) =>
			renderComponent(DataTableDate, {
				dateTime: row.original.updatedAt,
			}),
	},
	{
		accessorKey: 'participant',
		columnName: m.test_participants(),
		header: m.test_participants(),
		cell: ({ row }) => {
			return `${displayUserName(row.original.participant)} (${row.original.participant.username})`;
		},
	},
	{
		accessorKey: 'termId',
		columnName: m.activity_term(),
		header: m.activity_term(),
		cell: ({ row }) => {
			return row.original.term;
		},
	},
	{
		accessorKey: 'points',
		columnName: m.points(),
		header: m.points(),
		cell: ({ row }) => {
			return formatPoints(row.original.points) + (row.original.final ? '' : '*');
		},
	},
	{
		header: m.actions(),
		columnName: m.actions(),
		cell: ({ row, column }) => {
			return renderComponent(DataTableActions, {
				id: row.original.id,
				meta: column.columnDef.meta,
			});
		},
		enableHiding: false,
		id: 'actions',
	},
]);

export const tableConfig: TableConfig = $state({
	columns,
	filters,
	initialState,
	searchParam,
	columnHidingSave: 'listing_activities',
});
