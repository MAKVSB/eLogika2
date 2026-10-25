<script lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';
	import { Label } from '../label';
	import type { WithElementRef } from 'bits-ui';
	import * as Select from '../select';
	import type { ErrorObject, SelectOption, SelectOptions } from './types';
	import Loader from '../loader/loader.svelte';

	let {
		ref = $bindable(null),
		name,
		title,
		id,
		placeholder = '',
		required = false,
		value = $bindable(),
		options = $bindable([]),
		error = '',
		class: className,
		nullable,
		nullableText = 'Nothing',
		loading = $bindable(false),
		onchange,
		onValueChange,
		disabled = false,
		...restProps
	}: {
		title?: string;
		name: string;
		id: string;
		value: string | number | undefined;
		placeholder?: string;
		required?: boolean;
		options: SelectOptions;
		error: string | ErrorObject;
		nullable?: boolean;
		nullableText?: string;
		loading?: boolean;
		disabled?: boolean;
		onValueChange?: (newValue: string | number | undefined) => void;
	} & WithElementRef<HTMLAttributes<HTMLElement>> = $props();

	function findRecursive(
		options: SelectOptions<string | number>,
		searchedValue: string | number,
	): SelectOption | undefined {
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

	let triggerDisplay: string | number | undefined = $derived.by(() => {
		if (value) {
			const found = findRecursive(options, value);
			if (found) {
				return found.display;
			} else {
				return String(value);
			}
		} else {
			return undefined;
		}
	});
</script>

{#snippet renderOptions(options: SelectOptions, indent: number)}
	{#each options as option (option.value)}
		<Select.Item
			value={option.value}
			onclick={(e) => {
				value = option.value;
				onchange?.(e);
				onValueChange?.(option.value);
			}}
			disabled={option.enabled == false}
		>
			<span style="padding-left: {indent * 1.25}rem;">
				{#if option.tooltip}
					{option.display} ({option.tooltip})
				{:else}
					{option.display}
				{/if}
			</span>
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
	<Select.Root type="single" {name} value={String(value)} {required} {...restProps} {disabled}>
		<Select.Trigger {id} class="w-full overflow-hidden" {placeholder}>
			{#if loading}
				<Loader class="mx-auto"></Loader>
			{:else}
				{triggerDisplay && triggerDisplay !== '' ? triggerDisplay : placeholder}
			{/if}
		</Select.Trigger>
		<Select.Content>
			{#if nullable}
				<Select.Item
					value="none"
					onclick={(e) => {
						value = undefined;
						onchange?.(e);
						onValueChange?.(undefined);
					}}
				>
					<span class="text-gray-500">{nullableText}</span>
				</Select.Item>
			{/if}
			{@render renderOptions(options, 0)}
		</Select.Content>
	</Select.Root>
	{#if error}
		<p class="text-sm text-red-500">{error}</p>
	{/if}
</div>
