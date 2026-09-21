import type { InitialTableState } from '@tanstack/table-core';
import {
	renderComponent,
	SortButton,
	type ColDef,
	type TableConfig,
} from '$lib/components/ui/data-table/index.js';
import DataTableActions from './data-table-actions.svelte';
import DataTableCheckedBy from './data-table-checked-by.svelte';
import DataTableByUser from '$lib/components/ui/data-table/data-table-by-user.svelte';
import { QuestionCheckedByFilterEnum, QuestionFormatEnum, QuestionTypeEnum } from '$lib/api_types';
import type { QuestionListItemDTO } from '$lib/api_types';
import { FilterTypeEnum, type Filter } from '$lib/components/ui/data-table/filter';
import DataTableCheck from '$lib/components/ui/data-table/data-table-check.svelte';
import { m } from '$lib/paraglide/messages';
import { enumToOptions } from '$lib/utils';

export const searchParam = 'search';

export const initialState: InitialTableState = {
	pagination: {
		pageIndex: 0,
		pageSize: 30,
	},
};

export const filters: Filter[] = $state([]);

export const columns: ColDef<QuestionListItemDTO>[] = $state([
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
		columnName: m.question_title(),
		header: ({ column }) =>
			renderComponent(SortButton, {
				name: m.question_title(),
				sorted: column.getIsSorted(),
				onclick: column.getToggleSortingHandler(),
			}),
		filter: {
			type: FilterTypeEnum.STRING,
		},
	},
	{
		accessorKey: 'chapterId',
		columnName: m.question_chapter(),
		header: m.question_chapter(),
		cell: ({ row }) => {
			return row.original.chapterName;
		},
		filter: {
			type: FilterTypeEnum.SELECT,
			values: [],
			emptyValue: m.no_filter(),
		},
	},
	{
		accessorKey: 'categoryId',
		columnName: m.question_category(),
		header: m.question_category(),
		cell: ({ row }) => {
			return row.original.categoryName;
		},
		filter: {
			type: FilterTypeEnum.SELECT,
			values: [],
			emptyValue: m.no_filter(),
		},
	},
	{
		accessorKey: 'questionType',
		columnName: m.question_type(),
		header: m.question_type(),
		cell: ({ row }) => {
			return m.question_type_enum({ value: row.original.questionType });
		},
		filter: {
			type: FilterTypeEnum.SELECT,
			values: enumToOptions(QuestionTypeEnum, m.question_type_enum),
			emptyValue: m.no_filter(),
		},
	},
	{
		accessorKey: 'questionFormat',
		columnName: m.question_format(),
		header: m.question_format(),
		cell: ({ row }) => {
			return m.question_format_enum({ value: row.original.questionFormat });
		},
		filter: {
			type: FilterTypeEnum.SELECT,
			values: enumToOptions(QuestionFormatEnum, m.question_format_enum),
			emptyValue: m.no_filter(),
		},
	},
	{
		accessorKey: 'active',
		columnName: m.active(),
		header: m.active(),
		cell: ({ row, column }) => {
			return renderComponent(DataTableCheck, {
				checked: row.original.active,
				meta: column.columnDef.meta,
				id: row.original.id,
			});
		},
		id: 'active',
		filter: {
			type: FilterTypeEnum.SELECT,
			values: [
				{
					value: '1',
					display: m.yes_no({ value: 'true' }),
				},
				{
					value: '0',
					display: m.yes_no({ value: 'false' }),
				},
			],
			emptyValue: m.no_filter(),
		},
	},
	{
		accessorKey: 'checkedBy',
		columnName: m.question_checked_by(),
		header: m.question_checked_by(),
		cell: ({ row }) => {
			return renderComponent(DataTableCheckedBy, { users: row.original.checkedBy });
		},
		filter: {
			type: FilterTypeEnum.SELECT,
			values: enumToOptions(QuestionCheckedByFilterEnum),
			emptyValue: m.no_filter(),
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
		accessorKey: 'difficulty',
		columnName: m.difficulty(),
		header: m.difficulty(),
	},
	{
		header: m.actions(),
		columnName: m.actions(),
		cell: ({ row, column }) => {
			return renderComponent(DataTableActions, {
				id: row.original.id,
				checkedBy: row.original.checkedBy,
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
	columnHidingSave: 'listing_questions',
});
