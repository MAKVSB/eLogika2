import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig
} from '$lib/components/ui/data-table/index.js';
import DataTableActions from './data-table-actions.svelte';
import DataTableByUser from '$lib/components/ui/data-table/data-table-by-user.svelte';
import type { AnnouncementListItemDTO } from '$lib/api_types';
import { FilterTypeEnum, type Filter } from '$lib/components/ui/data-table/filter';
import { m } from '$lib/paraglide/messages';
import type { InitialTableState } from '@tanstack/table-core';

export const searchParam = 'search';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30
	}
};

export const filters: Filter[] = [
	{
		type: FilterTypeEnum.STRING,
		accessorKey: 'title',
		placeholder: m.filter_title()
	}
];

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
		size: 0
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
				onclick: column.getToggleSortingHandler()
			}),
		filter: {
			type: FilterTypeEnum.STRING,
			placeholder: m.filter_title()
		}
	},
	{
		accessorKey: 'createdBy',
		columnName: m.created_by(),
		header: m.created_by(),
		cell: ({ row }) => {
			return renderComponent(DataTableByUser, {
				user: row.original.createdBy,
				time: row.original.createdAt
			});
		}
	},
	{
		accessorKey: 'updatedBy',
		columnName: m.updated_by(),
		header: m.updated_by(),
		cell: ({ row }) => {
			return renderComponent(DataTableByUser, {
				user: row.original.updatedBy,
				time: row.original.updatedAt
			});
		}
	},
	{
		header: m.actions(),
		columnName: m.actions(),
		cell: ({ row, column }) => {
			return renderComponent(DataTableActions, {
				id: row.original.id,
				meta: column.columnDef.meta
			});
		},
		enableHiding: false,
		id: 'actions'
	}
]);

export const tableConfig: TableConfig = {
	columns,
	filters,
	initialState,
	searchParam
};
