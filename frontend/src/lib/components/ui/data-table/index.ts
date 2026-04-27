import SortButton from './data-table-sort-button.svelte';
import DataTable, { DataTableActionMode } from './data-table-component.svelte';
import type { ColumnDef, InitialTableState, RowData } from '@tanstack/table-core';
import type { Filter, InlineFilter } from './filter';

export { default as FlexRender } from './flex-render.svelte';
export { renderComponent, renderSnippet } from './render-helpers.js';
export { createSvelteTable } from './data-table.svelte';

export { SortButton, DataTable };

export type TableConfig = {
	columns: ColDef<any>[];
	filters?: Filter[];
	initialState?: InitialTableState;
	searchParam?: string;
	paginationMode?: DataTableActionMode;
	sortingMode?: DataTableActionMode;
	filterMode?: DataTableActionMode;
	columnHiding?: boolean;
	columnHidingSave?: string;
};

export type ExpandableRowConfig = {
	expandIfEmpty: boolean;
	dataAccessorKey: string;
	customComponent?: () => void;
	innerTableConfig?: TableConfig;
};

export type ColDef<T extends RowData, V = unknown> = ColumnDef<T, V> & {
	filter?: InlineFilter;
	accessorKey?: string;
	columnName: string;
	expandable?: ExpandableRowConfig;
	wordWrap?: boolean;
};
