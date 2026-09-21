<script lang="ts" generics="T">
	import CheckIcon from '@lucide/svelte/icons/check';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import type { HTMLAttributes } from 'svelte/elements';
	import { Label } from '../label';
	import type { WithElementRef } from 'bits-ui';
	import * as Command from '$lib/components/ui/command/index.js';
	import * as Popover from '$lib/components/ui/popover/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { cn } from '$lib/utils.js';
	import type { ErrorObject, SelectOption, SelectOptions } from './types';
	import Loader from '../loader/loader.svelte';

	let {
		value = $bindable(),
		title,
		id,
		name,
		sortfunc,
		placeholder,
		required,
		options,
		error,
		loading,
		disabled,
		searchable,
		onValueChange,
		class: className,
	}: {
		value: T[];
		title?: string;
		id: string;
		name: string;
		sortfunc?: (a: { display: string }, b: { display: string }) => number;
		placeholder?: string;
		required?: boolean;
		options: SelectOptions<T>;
		error: string | ErrorObject;
		loading?: boolean;
		disabled?: boolean;
		searchable?: boolean;
		onValueChange?: (newValue: T[]) => void;
	} & WithElementRef<HTMLAttributes<HTMLElement>> = $props();

	let sortedOptions: SelectOptions<T> = $derived(sortfunc ? options.sort(sortfunc) : options);
	let open = $state(false);

	function findRecursive(
		options: SelectOptions,
		searchedValue: T | undefined,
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

	function triggerDisplay(value: T | undefined) {
		if (value) {
			const found = findRecursive(options, value);
			if (found) {
				return String(found.display);
			} else {
				return String(value);
			}
		}
		return placeholder;
	}
</script>

{#snippet renderOptions(options: SelectOptions, indent: number)}
	{#each options as option (option.value)}
		<Command.Item
			value={option.display}
			onSelect={() => {
				if (value.includes(option.value)) {
					value = value.filter((s: T) => s != option.value);
				} else {
					value.push(option.value);
				}
				onValueChange?.(option.value);
			}}
			style="margin-left: {indent * 10.25}rem;"
		>
			<CheckIcon class={cn(value !== option.value && 'text-transparent')} />
			{option.display}
			{#if option.tooltip}
				({option.tooltip})
			{/if}
		</Command.Item>

		{#if option.childs}
			{@render renderOptions(option.childs, indent + 1)}
		{/if}
	{/each}
{/snippet}

<div class="flex flex-col gap-2 {className}">
	{#if title}
		<Label for={id}>{title} {required ? '*' : ''}</Label>
	{/if}

	<Popover.Root bind:open>
		<Popover.Trigger disabled={disabled || loading} {name} {id}>
			{#snippet child(props)}
				{#if loading}
					<Loader class="mx-auto"></Loader>
				{:else}
					<Button
						{...props}
						variant="outline"
						class="w-full justify-between"
						role="combobox"
						aria-expanded={open}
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
						<ChevronDownIcon class="opacity-50" />
					</Button>
				{/if}

				<ChevronDownIcon class="opacity-50" />
			{/snippet}
		</Popover.Trigger>
		<Popover.Content class="w-full max-w-svw p-0">
			<Command.Root>
				{#if searchable}
					<Command.Input placeholder="Search" />
				{/if}
				<Command.List>
					<Command.Empty></Command.Empty>
					<Command.Group>
						{@render renderOptions(sortedOptions, 0)}
					</Command.Group>
				</Command.List>
			</Command.Root>
		</Popover.Content>
	</Popover.Root>
	{#if error}
		<p class="text-sm text-red-500">{error}</p>
	{/if}
</div>
