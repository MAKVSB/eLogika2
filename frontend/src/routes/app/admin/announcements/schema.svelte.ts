import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import DataTableActions from './data-table-actions.svelte';
import DataTableByUser from '$lib/components/ui/data-table/data-table-by-user.svelte';
import type { AnnouncementListItemDTO } from '$lib/api_types';
import { FilterTypeEnum } from '$lib/components/ui/data-table/filter';
import { m } from '$lib/paraglide/messages';
import { getLocale } from '$lib/paraglide/runtime';
import type { InitialTableState } from '@tanstack/table-core';
import { SvelteDate } from 'svelte/reactivity';
import { formatDateTime } from '$lib/utils';

export const searchParam = 'search';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30,
	},
};

export const columns: ColDef<AnnouncementListItemDTO>[] = $state([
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
		accessorKey: 'title',
		columnName: m.announcement_title(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.announcement_title(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		filter: {
			type: FilterTypeEnum.STRING,
			placeholder: m.filter_title(),
		},
	},
	{
		accessorKey: 'createdBy',
		columnName: m.created_by(),
		header: m.created_by(),
		cell: ({ row }) => {
			return renderComponent(DataTableByUser, {
				user: row.original.createdBy,
				time: row.original.createdAt,
			});
		},
	},
	{
		accessorKey: 'updatedBy',
		columnName: m.updated_by(),
		header: m.updated_by(),
		cell: ({ row }) => {
			return renderComponent(DataTableByUser, {
				user: row.original.updatedBy,
				time: row.original.updatedAt,
			});
		},
	},
	{
		accessorKey: 'active',
		columnName: m.announcement_active(),
		header: m.announcement_active(),
		cell: ({ row }) => (row.original.active ? '✓' : '✗'),
	},
	{
		id: 'timeRange',
		columnName: m.announcement_time_range(),
		header: m.announcement_time_range(),
		cell: ({ row }) => {
			const { timeFrom, timeTo } = row.original;
			if (!timeFrom && !timeTo) {
				return m.announcement_time_always();
			}
			return [
				timeFrom ? formatDateTime(new SvelteDate(timeFrom), getLocale()) : '…',
				timeTo ? formatDateTime(new SvelteDate(timeTo), getLocale()) : '…',
			].join(' – ');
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
	initialState,
	searchParam,
	columnHidingSave: 'listing_admin_announcements',
});
