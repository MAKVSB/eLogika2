<script lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';
	import { Label } from '../label';
	import type { WithElementRef } from 'bits-ui';
	import * as Select from '../select';
	import type { ErrorObject, SelectOption, SelectOptions } from './types';
	import Loader from '../loader/loader.svelte';
	import { Button } from '../button';
	import { cn } from '$lib/utils.js';

	let {
		ref = $bindable(null),
		name,
		title,
		id,
		wide = false,
		placeholder = '',
		required = false,
		value = $bindable([]),
		options = $bindable([]),
		error = $bindable(''),
		class: className,
		classInner,
		onchange,
		loading = false,
		disabled = false,
		...restProps
	}: {
		title?: string;
		name: string;
		classInner?: string;
		id: string;
		value: string[];
		placeholder?: string;
		required?: boolean;
		wide?: boolean;
		options: SelectOptions;
		error: string | ErrorObject;
		loading?: boolean;
		disabled?: boolean;
	} & WithElementRef<HTMLAttributes<HTMLElement>> = $props();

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

	function triggerDisplay(value: string) {
		const found = findRecursive(options, value);
		if (found) {
			return found.display;
		} else {
			return String(value);
		}
	}
</script>

{#snippet renderOptions(options: SelectOptions, indent: number)}
	{#each options as option (option.value)}
		<Select.Item
			value={option.value as string}
			onclick={(e) => {
				onchange?.(e);
			}}
			disabled={option.enabled == false}
		>
			{#each { length: indent } as _, i (i)}
				&nbsp;&nbsp;&nbsp;&nbsp;
			{/each}
			{#if option.tooltip}
				{option.display} ({option.tooltip})
			{:else}
				{option.display}
			{/if}
		</Select.Item>
		{#if option.childs}
			{@render renderOptions(option.childs, indent + 1)}
		{/if}
	{/each}
{/snippet}

<div class="flex flex-col gap-2 {className}">
	{#if title}
		<Label for={id}>{title} {required ? '*' : ''}</Label>
	{/if}
	<Select.Root type="multiple" bind:value {required} {disabled} {...restProps}>
		<Select.Trigger
			{name}
			{id}
			class={cn('data-[size=default]:h-fit', wide ? 'w-full' : '', classInner)}
		>
			{#if loading}
				<Loader class="mx-auto"></Loader>
			{:else}
				<div class="flex flex-wrap items-end gap-y-2">
					{#each value as svalue, index (index)}
						<Button variant="default">
							{triggerDisplay(svalue)}
						</Button>
						{#if index + 1 != value.length}
							, &nbsp;
						{/if}
					{:else}
						{placeholder}
					{/each}
				</div>
			{/if}
		</Select.Trigger>
		<Select.Content>
			{@render renderOptions(options, 0)}
		</Select.Content>
	</Select.Root>
	{#if error}
		<p class="text-sm text-red-500">{error}</p>
	{/if}
</div>
