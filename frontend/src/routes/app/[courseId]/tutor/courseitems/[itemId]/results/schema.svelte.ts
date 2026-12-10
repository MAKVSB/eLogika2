import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import type { CourseItemResultsDTO, StudentAttendanceDTO } from '$lib/api_types';
import { FilterTypeEnum } from '$lib/components/ui/data-table/filter';
import { m } from '$lib/paraglide/messages';
import type { InitialTableState } from '@tanstack/table-core';
import { displayUserName, formatPoints } from '$lib/utils';
import { DataTableActionMode } from '$lib/components/ui/data-table/data-table-component.svelte';
import DataTableExpandableToggle from '$lib/components/ui/data-table/data-table-expandable-toggle.svelte';
import DataTableDate from '$lib/components/ui/data-table/data-table-date.svelte';
import DataTableActions from './data-table-actions.svelte';
import DataTableAttendance from './data-table-attendance.svelte';

export const searchParam = 'search';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30,
	},
};

export type ResultsRow = CourseItemResultsDTO & { attendance: StudentAttendanceDTO | null };

export const attendanceColumnIds = ['attendanceLectures', 'attendanceExercises'];

export const columns: ColDef<ResultsRow>[] = $state([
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
						accessorKey: 'termName',
						columnName: m.term_name(),
						header: m.term_name(),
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
					// {
					// 	accessorKey: 'passed',
					// 	columnName: m.course_item_passed(),
					// 	header: m.course_item_passed(),
					// 	cell: ({ row }) => {
					// 		return m.yes_no({ value: String(row.original.passed) });
					// 	}
					// },
					{
						accessorKey: 'selected',
						columnName: m.result_selected(),
						header: m.result_selected(),
						cell: ({ row }) => {
							return m.yes_no({ value: String(row.original.selected) });
						},
					},
					{
						header: m.actions(),
						columnName: m.actions(),
						cell: ({ row, column }) => {
							return renderComponent(DataTableActions, {
								testInstanceId: row.original.testInstanceId,
								activityInstanceId: row.original.activityInstanceId,
								courseItemId: row.original.courseItemId,
								testId: row.original.testId,
								selected: row.original.selected,
								resultId: row.original.id,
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
		id: 'attendanceLectures',
		columnName: m.attendance_lectures(),
		header: m.attendance_lectures(),
		cell: ({ row }) =>
			renderComponent(DataTableAttendance, {
				attendance: row.original.attendance,
				kind: 'lectures',
			}),
	},
	{
		id: 'attendanceExercises',
		columnName: m.attendance_exercises(),
		header: m.attendance_exercises(),
		cell: ({ row }) =>
			renderComponent(DataTableAttendance, {
				attendance: row.original.attendance,
				kind: 'exercises',
			}),
	},
]);

export const tableConfig: TableConfig = $state({
	columns,
	initialState,
	searchParam,
	paginationMode: DataTableActionMode.DISABLED,
	sortingMode: DataTableActionMode.FRONTEND,
	filterMode: DataTableActionMode.FRONTEND,
	columnHidingSave: 'listing_results',
});
