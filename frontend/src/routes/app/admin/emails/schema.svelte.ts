import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import DataTableActions from './data-table-actions.svelte';
import DataTableByUser from '$lib/components/ui/data-table/data-table-by-user.svelte';
import { FilterTypeEnum } from '$lib/components/ui/data-table/filter';
import type { EmailMessageDTO } from '$lib/api_types';
import { m } from '$lib/paraglide/messages';
import DataTableDate from '$lib/components/ui/data-table/data-table-date.svelte';

export const searchParam = 'search';

export const initialState = {};

export const columns: ColDef<EmailMessageDTO>[] = $state([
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
		accessorKey: 'subject',
		columnName: m.email_subject(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.email_subject(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		filter: {
			type: FilterTypeEnum.STRING,
		},
	},
	{
		accessorKey: 'createdBy',
		columnName: m.created_by(),
		header: m.created_by(),
		cell: ({ row }) => {
			return renderComponent(DataTableByUser, {
				user: row.original.sender,
				time: row.original.createdAt,
			});
		},
	},
	{
		accessorKey: 'scheduledFor',
		columnName: m.email_scheduled_for(),
		header: m.email_scheduled_for(),
		cell: ({ row }) => {
			return renderComponent(DataTableDate, {
				dateTime: row.original.scheduledFor,
			});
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
	columnHidingSave: 'listing_admin_emails',
});
