import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import type { JoinedStudentDTO } from '$lib/api_types';
import { FilterTypeEnum } from '$lib/components/ui/data-table/filter';
import { m } from '$lib/paraglide/messages';
import DataTableActions from './data-table-actions.svelte';
import DataTableDate from '$lib/components/ui/data-table/data-table-date.svelte';
import type { InitialTableState } from '@tanstack/table-core';
import { displayUserName, formatPoints } from '$lib/utils';
import DataTableExpandableToggle from '$lib/components/ui/data-table/data-table-expandable-toggle.svelte';
import { DataTableActionMode } from '$lib/components/ui/data-table/data-table-component.svelte';
import DataTableActionsInner from './data-table-actions-inner.svelte';

export const searchParam = 'search';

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
		expandable: {
			expandIfEmpty: true,
			dataAccessorKey: 'results',
			innerTableConfig: {
				columns: [
					{
						accessorKey: 'row_index',
						header: 'ID',
						columnName: 'ID',
						cell: ({ row, table }) => {
							return (
								table.getState().pagination.pageIndex * table.getState().pagination.pageSize +
								row.index +
								1
							);
						},
						enableHiding: false,
						size: 0,
					},
					{
						accessorKey: 'courseItemName',
						columnName: m.courseitem(),
						header: m.courseitem(),
					},
					{
						accessorKey: 'startedAt',
						columnName: m.test_instance_time(),
						header: m.test_instance_time(),
						cell: ({ row }) =>
							renderComponent(DataTableDate, {
								dateTime: row.original.startedAt,
							}),
					},
					{
						accessorKey: 'points',
						columnName: m.points_real(),
						header: m.points_real(),
						cell: ({ row }) => {
							if (row.original.final) {
								return formatPoints(row.original.points);
							} else {
								return formatPoints(row.original.points) + '*';
							}
						},
					},
					{
						header: m.actions(),
						columnName: m.actions(),
						cell: ({ row, column }) => {
							return renderComponent(DataTableActionsInner, {
								testInstanceId: row.original.testInstanceId,
								activityInstanceId: row.original.activityInstanceId,
								courseItemId: row.original.courseItemId,
								testId: row.original.testId,
								meta: column.columnDef.meta,
							});
						},
						enableHiding: false,
						id: 'actions',
					},
				],
				filters: [],
				initialState: {},
				paginationMode: DataTableActionMode.DISABLED,
				sortingMode: DataTableActionMode.DISABLED,
				filterMode: DataTableActionMode.DISABLED,
				columnHiding: false,
			},
		},
		cell: ({ row, table }) =>
			renderComponent(DataTableExpandableToggle, {
				row,
				index: String(table.getRowModel().rows.findIndex((r) => r.id === row.id) + 1),
			}),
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
	{
		accessorKey: 'deletedAt',
		columnName: m.course_item_term_user_signedoutat(),
		header: m.course_item_term_user_signedoutat(),
		cell: ({ row }) => {
			return renderComponent(DataTableDate, {
				dateTime: row.original.deletedAt,
			});
		},
	},
	{
		accessorKey: 'points',
		columnName: m.points_real(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.points_real(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
	},
	{
		accessorKey: 'solved',
		columnName: m.course_item_passed(),
		header: m.course_item_passed(),
		cell: ({ row }) => {
			return m.yes_no({ value: String(row.original.passed) });
		},
	},
	{
		header: m.actions(),
		columnName: m.actions(),
		cell: ({ row }) => {
			return renderComponent(DataTableActions, {
				userId: row.original.userId,
				isJoined: row.original.deletedAt == null,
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
	columnHidingSave: 'listing_courseitem_term_students',
});
