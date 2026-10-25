<script lang="ts" generics="T">
	import CheckIcon from '@lucide/svelte/icons/check';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import type { HTMLAttributes } from 'svelte/elements';
	import { Label } from '../label';
	import { tick } from 'svelte';
	import type { WithElementRef } from 'bits-ui';
	import * as Command from '$lib/components/ui/command/index.js';
	import * as Popover from '$lib/components/ui/popover/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { cn } from '$lib/utils.js';
	import type { ErrorObject, SelectOption, SelectOptions } from './types';
	import Loader from '../loader/loader.svelte';

	let {
		value = $bindable(),
		nullable,
		title,
		name,
		id,
		sortfunc,
		placeholder,
		required,
		options,
		error = '',
		loading,
		disabled,
		searchable = true,
		onValueChange,
		class: className,
	}: {
		value: T | undefined;
		nullable: boolean;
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
		onValueChange?: (newValue: T | undefined) => void;
	} & WithElementRef<HTMLAttributes<HTMLElement>> = $props();

	let sortedOptions: SelectOptions<T> = $derived(sortfunc ? options.sort(sortfunc) : options);

	let open = $state(false);
	let triggerRef = $state<HTMLButtonElement>(null!);

	// We want to refocus the trigger button when the user selects
	// an item from the list so users can continue navigating the
	// rest of the form with the keyboard.
	function closeAndFocusTrigger() {
		open = false;
		tick().then(() => {
			triggerRef?.focus();
		});
	}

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
				value = option.value;
				closeAndFocusTrigger();
				onValueChange?.(option.value);
			}}
		>
			<CheckIcon class={cn(value !== option.value && 'text-transparent')} />
			<span style="padding-left: {indent * 1.25}rem;">
				{option.display}
				{#if option.tooltip}
					({option.tooltip})
				{/if}
			</span>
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
		<Popover.Trigger bind:ref={triggerRef} disabled={disabled || loading} {name} {id}>
			{#snippet child({ props })}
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
						{triggerDisplay(value)}
					{/if}
					<ChevronDownIcon class="opacity-50" />
				</Button>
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
						{#if nullable}
							<Command.Item
								value=""
								onSelect={() => {
									value = undefined;
									onValueChange?.(undefined);
									closeAndFocusTrigger();
								}}
							>
								<CheckIcon class={cn(value !== undefined && 'text-transparent')} />
								<span class="text-gray-500">{placeholder}</span>
							</Command.Item>
						{/if}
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
