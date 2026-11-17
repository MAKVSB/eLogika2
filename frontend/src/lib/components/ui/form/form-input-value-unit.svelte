<script lang="ts">
	import { Label } from '../label';
	import * as InputGroup from '../input-group';
	import * as Select from '../select';
	import type { ErrorObject, SelectOptions } from './types';

	let {
		title,
		name,
		id,
		value = $bindable(0),
		unit = $bindable(),
		unitOptions,
		defaultUnit,
		error = '',
		disabled = false,
		required = false,
		class: className,
	}: {
		title?: string;
		name: string;
		id: string;
		value: number;
		unit: string | undefined;
		unitOptions: SelectOptions<string>;
		defaultUnit?: string;
		error: string | ErrorObject;
		disabled?: boolean;
		required?: boolean;
		class?: string;
	} = $props();

	// Pre-fill the unit when nothing was entered yet, so the field never shows blank.
	$effect(() => {
		if (!unit) {
			unit = defaultUnit ?? unitOptions[0]?.value;
		}
	});

	let unitDisplay = $derived(unitOptions.find((option) => option.value === unit)?.display ?? '');
</script>

<div class="flex flex-col gap-2 {className}">
	{#if title}
		<Label for={id}>{title} {required ? '*' : ''}</Label>
	{/if}
	<InputGroup.Root>
		<InputGroup.Input
			{id}
			{name}
			type="number"
			class="[appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
			bind:value
			{disabled}
			{required}
		/>
		<InputGroup.Addon align="inline-end" class="p-0">
			<Select.Root type="single" bind:value={unit} {disabled} name="{name}_unit">
				<Select.Trigger
					class="h-full w-auto rounded-none border-0 bg-transparent px-2 shadow-none focus-visible:ring-0"
					size="sm"
				>
					{unitDisplay}
				</Select.Trigger>
				<Select.Content>
					{#each unitOptions as option (option.value)}
						<Select.Item value={option.value}>{option.display}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		</InputGroup.Addon>
	</InputGroup.Root>
	{#if error}
		<p class="text-sm text-red-500">{error}</p>
	{/if}
</div>
