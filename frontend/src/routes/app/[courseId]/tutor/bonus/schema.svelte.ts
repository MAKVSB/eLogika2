import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import DataTableByUser from '$lib/components/ui/data-table/data-table-by-user.svelte';
import type { AutoBonusAsssignmentDTO } from '$lib/api_types';
import { FilterTypeEnum } from '$lib/components/ui/data-table/filter';
import { m } from '$lib/paraglide/messages';
import type { InitialTableState } from '@tanstack/table-core';
import DataTablePointsInput from './data-table-points-input.svelte';
import { DataTableActionMode } from '$lib/components/ui/data-table/data-table-component.svelte';
import { displayUserName } from '$lib/utils';

export const searchParam = 'points_search';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30,
	},
};

export const columns: ColDef<AutoBonusAsssignmentDTO>[] = $state([
	{
		accessorKey: 'row_index',
		header: 'ID',
		columnName: 'ID',
		cell: ({ row }) => {
			return row.index + 1;
		},
		enableHiding: false,
		size: 0,
	},
	{
		id: 'student.username',
		accessorKey: 'student.username',
		columnName: m.bonus_login(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.bonus_login(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		filter: {
			type: FilterTypeEnum.STRING,
		},
		cell: ({ row }) => {
			return row.original.student.username;
		},
	},
	{
		accessorKey: 'student',
		columnName: m.bonus_student_name(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.bonus_student_name(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		filter: {
			type: FilterTypeEnum.STRING,
		},
		accessorFn: (row) => displayUserName(row.student, true),
		cell: ({ row }) => {
			return displayUserName(row.original.student, true);
		},
	},
	{
		accessorKey: 'points',
		header: m.bonus_points(),
		columnName: m.bonus_points(),
		cell: ({ row, column }) => {
			return renderComponent(DataTablePointsInput, {
				id: row.original.studentId,
				initialValue: row.original.points,
				meta: column.columnDef.meta,
			});
		},
		enableHiding: false,
		id: 'points',
	},
	{
		accessorKey: 'assignedBy',
		columnName: m.updated_by(),
		header: m.updated_by(),
		cell: ({ row }) => {
			return renderComponent(DataTableByUser, {
				user: row.original.assignedBy,
				time: row.original.assignedAt,
			});
		},
	},
]);

export const tableConfig: TableConfig = $state({
	columns,
	initialState,
	searchParam,
	paginationMode: DataTableActionMode.FRONTEND,
	sortingMode: DataTableActionMode.FRONTEND,
	filterMode: DataTableActionMode.FRONTEND,
	columnHiding: true,
	columnHidingSave: 'listing_bonus_points',
});
