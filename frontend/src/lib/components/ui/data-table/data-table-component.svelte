<script module lang="ts">
	export enum DataTableActionMode {
		BACKEND,
		FRONTEND,
		DISABLED
	}
</script>

<script lang="ts" generics="TData extends Record<string, any>, TValue">
	import {
		type PaginationState,
		type RowSelectionState,
		type ColumnFiltersState,
		type SortingState,
		type TableState,
		type InitialTableState,
		type ColumnSizingState,
		getCoreRowModel,
		getFilteredRowModel,
		getPaginationRowModel,
		getSortedRowModel,
		type TableOptions,
		type VisibilityState,
		getExpandedRowModel,
		type ExpandedState
	} from '@tanstack/table-core';
	import {
		createSvelteTable,
		DataTable,
		FlexRender,
		type ColDef,
		type ExpandableRowConfig
	} from '$lib/components/ui/data-table/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Select from '$lib/components/ui/select';
	import {
		type Filter,
		type FilterSelect,
		FilterTypeEnum,
		type InlineFilterSelect
	} from './filter';
	import { m } from '$lib/paraglide/messages';
	import { page } from '$app/state';
	import { decodeBase64UrlToJson } from '$lib/services/api.svelte';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { type Table as Tabl } from '@tanstack/table-core';
	import { DataTableSearchParams } from '$lib/api_types_static';
	import * as Pagination from '$lib/components/ui/pagination/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import Loader from '../loader/loader.svelte';
	import FunnelIcon from '@lucide/svelte/icons/funnel';
	import type { SelectOption, SelectOptions } from '../form/types';

	type DataTableProps<TData, TValue> = {
		data: TData[];
		rowCount: number;
		columns: ColDef<TData, TValue>[];
		filters?: Filter[];
		refetch?: (state: TableState, queryString: string) => void;
		selectionChange?: (
			rowSelection: RowSelectionState,
			all: boolean,
			rowsCopy: Map<string, TData>
		) => void;
		initialState?: InitialTableState;
		paginationMode?: DataTableActionMode;
		sortingMode?: DataTableActionMode;
		filterMode?: DataTableActionMode;
		columnHiding?: boolean;
		columnHidingSave?: string;
		searchParam?: string;
		replaceState?: boolean;
	};

	let {
		data,
		columns,
		filters,
		refetch,
		selectionChange,
		initialState,
		rowCount: rc,
		paginationMode = DataTableActionMode.BACKEND,
		sortingMode = DataTableActionMode.BACKEND,
		filterMode = DataTableActionMode.BACKEND,
		columnHiding = true,
		columnHidingSave,
		searchParam,
		replaceState = false
	}: DataTableProps<TData, TValue> = $props();

	let paginationState = $state<PaginationState>({
		pageIndex: 0,
		pageSize: 30
	});
	let rowSelectionState = $state<RowSelectionState>({});
	let selectedRowsCopies = $state(new Map<string, any>());
	let filtersState = $state<ColumnFiltersState>([]);
	let sortingState = $state<SortingState>([]);
	let sizingState = $state<ColumnSizingState>({});
	let visibilityState = $state<VisibilityState>({});
	let expandedState = $state<ExpandedState>({});

	let expandable = $state<ExpandableRowConfig>();
	let reloading = $state(true);
	let queryStringCache = $state<string | null>(null);

	$effect(() => {
		if (data) {
			reloading = false;
		}
	});

	let refetch_timer: NodeJS.Timeout;
	const refetch_debounce = () => {
		clearTimeout(refetch_timer);
		refetch_timer = setTimeout(() => {
			if (!table) return;

			const state = table.getState();
			const queryString = DataTableSearchParams.fromDataTable(state).toURL();

			if (queryStringCache != queryString) {
				reloading = true;
			}
			queryStringCache = queryString;

			if (refetch) {
				refetch(state, queryString);
			}
			if (searchParam) {
				const newUrl = new URL(page.url);
				newUrl.searchParams.set(searchParam, queryString);
				goto(newUrl, { replaceState });
			}
		}, 500);
	};

	let selection_timer: NodeJS.Timeout;
	const selection_debounce = () => {
		clearTimeout(selection_timer);
		selection_timer = setTimeout(() => {
			if (!table) return;
			if (selectionChange) {
				selectionChange(rowSelectionState, table.getIsAllPageRowsSelected(), selectedRowsCopies);
			}
		}, 0);
	};

	let table: null | Tabl<TData> = $state(null);

	onMount(() => {
		if (searchParam) {
			const encodedParams = page.url.searchParams.get(searchParam);
			queryStringCache = encodedParams;
			if (encodedParams) {
				initialState = {
					...initialState,
					...decodeBase64UrlToJson(encodedParams)
				};
			}
		}

		if (initialState) {
			if (initialState.columnFilters) {
				filtersState = initialState.columnFilters;
			}
			if (initialState.sorting) {
				sortingState = initialState.sorting;
			}
			if (initialState.pagination) {
				paginationState = {
					...paginationState,
					...initialState.pagination
				};
			}
			if (initialState.columnVisibility) {
				visibilityState = initialState.columnVisibility;
			}
		}

		if (columnHiding && columnHidingSave) {
			const localStorageVal = localStorage.getItem(columnHidingSave);
			if (localStorageVal) {
				visibilityState = JSON.parse(localStorageVal);
			}
		}

		const tableOptions: Partial<TableOptions<TData>> = {
			get data() {
				return data;
			},
			columns,
			getCoreRowModel: getCoreRowModel(),
			getRowId(originalRow, index): string {
				return String(paginationState.pageIndex * paginationState.pageSize + index);
			},
			onColumnVisibilityChange: (updater) => {
				if (typeof updater === 'function') {
					visibilityState = updater(visibilityState);
				} else {
					visibilityState = updater;
				}
				if (columnHiding && columnHidingSave) {
					localStorage.setItem(columnHidingSave, JSON.stringify(visibilityState));
				}
			},
			state: {
				get pagination() {
					return paginationState;
				},
				get sorting() {
					return sortingState;
				},
				get columnFilters() {
					return filtersState;
				},
				get rowSelection() {
					return rowSelectionState;
				},
				get columnSizing() {
					return sizingState;
				},
				get columnVisibility() {
					return visibilityState;
				},
				get expanded() {
					return expandedState;
				}
			}
		};

		for (const column of columns) {
			if (column.expandable) {
				tableOptions.onExpandedChange = (updater) => {
					if (typeof updater === 'function') {
						expandedState = updater(expandedState);
					} else {
						expandedState = updater;
					}
				};
				tableOptions.getExpandedRowModel = getExpandedRowModel();
				if (column.expandable.expandIfEmpty) {
					tableOptions.getRowCanExpand = () => true;
				}
				expandable = column.expandable;
				break;
			}
		}
		switch (paginationMode) {
			case DataTableActionMode.BACKEND:
				tableOptions.rowCount = rc;
				tableOptions.manualPagination = true;
				tableOptions.onPaginationChange = (updater) => {
					if (typeof updater === 'function') {
						paginationState = updater(paginationState);
					} else {
						paginationState = updater;
					}
					refetch_debounce();
				};
				break;
			case DataTableActionMode.FRONTEND:
				tableOptions.rowCount = rc;
				tableOptions.getPaginationRowModel = getPaginationRowModel();
				tableOptions.onPaginationChange = (updater) => {
					if (typeof updater === 'function') {
						paginationState = updater(paginationState);
					} else {
						paginationState = updater;
					}
				};
				break;
		}

		switch (sortingMode) {
			case DataTableActionMode.BACKEND:
				tableOptions.manualSorting = true;
				tableOptions.maxMultiSortColCount = 1;
				tableOptions.onSortingChange = (updater) => {
					if (typeof updater === 'function') {
						sortingState = updater(sortingState);
					} else {
						sortingState = updater;
					}
					refetch_debounce();
				};
				break;
			case DataTableActionMode.FRONTEND:
				tableOptions.maxMultiSortColCount = 1;
				tableOptions.getSortedRowModel = getSortedRowModel();
				tableOptions.onSortingChange = (updater) => {
					if (typeof updater === 'function') {
						sortingState = updater(sortingState);
					} else {
						sortingState = updater;
					}
				};
				break;
		}

		switch (filterMode) {
			case DataTableActionMode.BACKEND:
				tableOptions.manualFiltering = true;
				tableOptions.onColumnFiltersChange = (updater) => {
					if (typeof updater === 'function') {
						filtersState = updater(filtersState);
					} else {
						filtersState = updater;
					}
					refetch_debounce();
				};
				break;
			case DataTableActionMode.FRONTEND:
				tableOptions.getFilteredRowModel = getFilteredRowModel();
				tableOptions.onColumnFiltersChange = (updater) => {
					if (typeof updater === 'function') {
						filtersState = updater(filtersState);
					} else {
						filtersState = updater;
					}
				};
				break;
		}

		if (columns.find((v) => v.id == 'select')) {
			tableOptions.onRowSelectionChange = (updater) => {
				if (typeof updater === 'function') {
					rowSelectionState = updater(rowSelectionState);
				} else {
					rowSelectionState = updater;
				}
				syncSelectedRows();
				selection_debounce();
			};
		}

		table = createSvelteTable(tableOptions as TableOptions<TData>);
	});

	function syncSelectedRows() {
		if (table) {
			if (table.getIsAllPageRowsSelected()) {
				selectedRowsCopies.clear();
			} else {
				for (const row of table.getRowModel().rows) {
					if (rowSelectionState[row.id]) {
						selectedRowsCopies.set(row.id, row.original);
					} else {
						selectedRowsCopies.delete(row.id);
					}
				}
			}
		}
	}

	function findRecursive(options: SelectOptions, searchedValue: string): SelectOption | undefined {
		for (const option of options) {
			if (option.value == searchedValue) {
				return option;
			}
			if (option.childs) {
				const res = findRecursive(option.childs, searchedValue);
				if (res) {
					return res;
				}
			}
		}
	}

	function getFilterValue(filter: FilterSelect | InlineFilterSelect, accessorKey: string) {
		if (!table) return '';
		const value = table.getColumn(accessorKey)?.getFilterValue() as string;
		if (value) {
			const valueItem = findRecursive(filter.values, value);
			if (valueItem) {
				return valueItem.display;
			}
			return value;
		} else {
			return filter.placeholder ?? filter.emptyValue ?? '';
		}
	}
</script>

{#if table}
	<div class="flex flex-col gap-4">
		{#if filters && filters.length > 0}
			<div class="flex flex-col gap-2 overflow-auto lg:flex-row lg:items-center">
				{#each filters as filter (filter.accessorKey + filter.type)}
					{#if filter.accessorKey}
						{#if filter.type === FilterTypeEnum.SELECT}
							<Select.Root
								type="single"
								value={table.getColumn(filter.accessorKey)?.getFilterValue() as string}
							>
								<Select.Trigger>
									{getFilterValue(filter, filter.accessorKey)}
								</Select.Trigger>
								<Select.Content>
									<Select.Item
										value=""
										onclick={() => {
											table && table.getColumn(filter.accessorKey)?.setFilterValue(null);
										}}>{filter.emptyValue}</Select.Item
									>
									{#each filter.values as value (value.value)}
										<Select.Item
											value={value.value as string}
											onclick={() => {
												if (table) {
													const column = table.getColumn(filter.accessorKey);
													if (column) {
														column.setFilterValue(String(value.value));
													} else {
														console.error('COLUMN NOT FOUND', filter.accessorKey);
													}
												} else {
													console.error('TABLE NOT INITIATED');
												}
											}}>{value.display}</Select.Item
										>
									{/each}
								</Select.Content>
							</Select.Root>
						{:else if filter.type === FilterTypeEnum.STRING}
							<Input
								placeholder={filter.placeholder}
								value={(table.getColumn(filter.accessorKey)?.getFilterValue() as string) ?? ''}
								onchange={(e) => {
									table &&
										table.getColumn(filter.accessorKey)?.setFilterValue(e.currentTarget.value);
								}}
								onfocus={(e) => (e.target as HTMLInputElement)?.select()}
								class="max-w-sm"
							/>
						{/if}
					{/if}
				{/each}
			</div>
		{/if}

		<div class="rounded-md border">
			<Table.Root>
				<Table.Header>
					{#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
						<Table.Row>
							{#each headerGroup.headers as header (header.id)}
								<Table.Head
									style={`width: ${header.getSize()}px`}
									class="border-accent relative border-r"
								>
									{@const filter = (header.column.columnDef as ColDef<TData>).filter}
									{@const accessorKey = (header.column.columnDef as ColDef<TData>).accessorKey}
									{#if !header.isPlaceholder}
										{@const filterValue = accessorKey
											? table.getColumn(accessorKey)?.getFilterValue()
											: null}
										<div class="flex flex-col py-2">
											<div class="flex flex-row items-center gap-4">
												<FlexRender
													content={header.column.columnDef.header}
													context={header.getContext()}
												/>
												{#if filter}
													<Button
														variant={filterValue ? 'default' : 'ghost'}
														onclick={() => {
															if (filter.isOpen == undefined && filterValue) {
																filter.isOpen = false;
																return;
															}
															filter.isOpen = !filter.isOpen;
														}}
														tabindex={-1}
													>
														<FunnelIcon size={5}></FunnelIcon>
													</Button>
												{/if}
											</div>
											{#if accessorKey && filter && (filter.isOpen || (filter.isOpen == undefined && filterValue))}
												{#if filter.type === FilterTypeEnum.SELECT}
													<Select.Root type="single" value={filterValue as string}>
														<Select.Trigger class="w-full">
															{getFilterValue(filter, accessorKey)}
														</Select.Trigger>
														<Select.Content>
															<Select.Item
																value=""
																onclick={() => {
																	table && table.getColumn(accessorKey)?.setFilterValue(null);
																}}>{filter.emptyValue}</Select.Item
															>
															{#each filter.values as value (value.value)}
																<Select.Item
																	value={value.value as string}
																	onclick={() => {
																		if (table) {
																			const column = table.getColumn(accessorKey);
																			if (column) {
																				column.setFilterValue(String(value.value));
																			} else {
																				console.error('COLUMN NOT FOUND', accessorKey);
																			}
																		} else {
																			console.error('TABLE NOT INITIATED');
																		}
																	}}>{value.display}</Select.Item
																>
															{/each}
														</Select.Content>
													</Select.Root>
												{:else if filter.type === FilterTypeEnum.STRING}
													<Input
														placeholder={filter.placeholder}
														value={(table.getColumn(accessorKey)?.getFilterValue() as string) ?? ''}
														oninput={(e) => {
															table &&
																table.getColumn(accessorKey)?.setFilterValue(e.currentTarget.value);
														}}
														class="w-full"
													/>
												{/if}
											{/if}
										</div>
									{/if}
								</Table.Head>
							{/each}
						</Table.Row>
					{/each}
				</Table.Header>
				<Table.Body>
					{#if reloading}
						<Table.Row>
							<Table.Cell colspan={200} class="w-full">
								<div class="mx-auto flex justify-center text-center">
									<Loader width={150} height={150}></Loader>
								</div>
							</Table.Cell>
						</Table.Row>
					{:else}
						{#each table.getRowModel().rows as row (row.id)}
							<Table.Row
								data-state={row.getIsSelected() && 'selected'}
								class={row.original.source && row.original.source != '' ? 'opacity-70' : ''}
							>
								{#each row.getVisibleCells() as cell (cell.id)}
									<Table.Cell
										class={(cell.column.columnDef as ColDef<TData>).wordWrap
											? 'break-words whitespace-normal'
											: ''}
									>
										<FlexRender content={cell.column.columnDef.cell} context={cell.getContext()} />
									</Table.Cell>
								{/each}
							</Table.Row>
							{#if expandable && row.getIsExpanded()}
								<tr>
									<td colSpan={row.getAllCells().length} class="p-4">
										{#if expandable.customComponent}{:else if expandable.innerTableConfig}
											<DataTable
												data={row.original[expandable.dataAccessorKey]}
												rowCount={row.original[expandable.dataAccessorKey].length}
												{...expandable.innerTableConfig}
											></DataTable>
										{/if}
									</td>
								</tr>
							{/if}
						{:else}
							<Table.Row>
								<Table.Cell colspan={columns.length} class="h-24 text-center"
									>{m.datatable_noresults()}</Table.Cell
								>
							</Table.Row>
						{/each}
					{/if}
				</Table.Body>
			</Table.Root>
			{#if paginationMode != DataTableActionMode.DISABLED || columnHiding}
				<div class="flex w-full justify-evenly space-x-4 overflow-auto p-4">
					{#if paginationMode != DataTableActionMode.DISABLED}
						<p class="w-full">
							{m.page_number({
								current: table.getState().pagination.pageIndex + 1,
								total: Math.ceil(rc / paginationState.pageSize)
							})}
						</p>
					{/if}
					{#if columnHiding}
						<DropdownMenu.Root>
							<DropdownMenu.Trigger>
								{#snippet child({ props })}
									<Button variant="outline" tabindex={-1} {...props}>
										{m.column_visibility()}
									</Button>
								{/snippet}
							</DropdownMenu.Trigger>
							<DropdownMenu.Content class="w-56">
								<DropdownMenu.Group>
									{#each table.getAllColumns().filter((v) => v.getCanHide()) as column (column.id)}
										<DropdownMenu.CheckboxItem
											bind:checked={
												() => column.getIsVisible(),
												(v) => {
													column.toggleVisibility(!!v);
												}
											}
										>
											{(column.columnDef as ColDef<TData>).columnName}
										</DropdownMenu.CheckboxItem>
									{/each}
								</DropdownMenu.Group>
							</DropdownMenu.Content>
						</DropdownMenu.Root>
					{/if}
					{#if paginationMode != DataTableActionMode.DISABLED}
						<Pagination.Root
							class="justify-end"
							count={rc}
							page={paginationState.pageIndex + 1}
							perPage={paginationState.pageSize}
							onPageChange={(e) => {
								table?.setPageIndex(e - 1);
							}}
						>
							{#snippet children({ pages, currentPage })}
								<Pagination.Content>
									<Pagination.Item>
										<Pagination.PrevButton />
									</Pagination.Item>
									{#each pages as page (page.key)}
										{#if page.type === 'ellipsis'}
											<Pagination.Item>
												<Pagination.Ellipsis />
											</Pagination.Item>
										{:else}
											<Pagination.Item>
												<Pagination.Link {page} isActive={currentPage === page.value}>
													{page.value}
												</Pagination.Link>
											</Pagination.Item>
										{/if}
									{/each}
									<Pagination.Item>
										<Pagination.NextButton />
									</Pagination.Item>
								</Pagination.Content>
							{/snippet}
						</Pagination.Root>
					{/if}
				</div>
			{/if}
		</div>
	</div>
{/if}
