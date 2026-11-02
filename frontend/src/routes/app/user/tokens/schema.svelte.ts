import {
	renderComponent,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import DataTableActions from './data-table-actions.svelte';
import type { UserAPiTokenDTO } from '$lib/api_types';
import { m } from '$lib/paraglide/messages';
import type { InitialTableState } from '@tanstack/table-core';
import { DataTableActionMode } from '$lib/components/ui/data-table/data-table-component.svelte';
import { SvelteDate } from 'svelte/reactivity';
import { formatDateTime } from '$lib/utils';
import { getLocale } from '$lib/paraglide/runtime';

export const searchParam = 'search';

export const initialState: InitialTableState = {};

export const columns: ColDef<UserAPiTokenDTO>[] = $state([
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
	{
		accessorKey: 'name',
		columnName: m.token_name(),
		header: m.token_name(),
	},
	{
		accessorKey: 'issuedAt',
		columnName: m.token_issued_at(),
		header: m.token_issued_at(),
		cell: ({ row }) => {
			return formatDateTime(new SvelteDate(row.original.issuedAt), getLocale());
		},
	},
	{
		accessorKey: 'expiresAt',
		columnName: m.token_expires_at(),
		header: m.token_expires_at(),
		cell: ({ row }) => {
			return formatDateTime(new SvelteDate(row.original.expiresAt), getLocale());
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
	paginationMode: DataTableActionMode.DISABLED,
	sortingMode: DataTableActionMode.FRONTEND,
	filterMode: DataTableActionMode.FRONTEND,
	columnHiding: false,
});
