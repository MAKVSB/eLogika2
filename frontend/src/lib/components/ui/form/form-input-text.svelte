<script lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';
	import { Input } from '../input';
	import { Label } from '../label';
	import type { WithElementRef } from 'bits-ui';
	import type { ErrorObject } from './types';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { CircleQuestionMark } from '@lucide/svelte';

	let {
		ref = $bindable(null),
		name,
		title,
		id,
		type = 'text',
		placeholder = '',
		tooltip,
		required = false,
		value = $bindable(''),
		error = '',
		disabled = false,
		class: className,
		innerClass,
		...restProps
	}: {
		title?: string;
		name: string;
		id: string;
		type?: string;
		placeholder?: string;
		tooltip?: string;
		required?: boolean;
		value: string | number | null;
		error: string | ErrorObject;
		disabled?: boolean;
		innerClass?: string;
		step?: string;
	} & WithElementRef<HTMLAttributes<HTMLElement>> = $props();
</script>

<div class="flex flex-col gap-2 {className}">
	{#if title}
		<div class="flex flex-row gap-2">
			<Label for={id}>{title} {required ? '*' : ''}</Label>
			{#if tooltip}
				<Tooltip.Provider>
					<Tooltip.Root>
						<Tooltip.Trigger><CircleQuestionMark size="1rem" /></Tooltip.Trigger>
						<Tooltip.Content>
							<p>{tooltip}</p>
						</Tooltip.Content>
					</Tooltip.Root>
				</Tooltip.Provider>
			{/if}
		</div>
	{/if}
	<Input
		{id}
		bind:value
		{placeholder}
		class={innerClass}
		{required}
		{type}
		{...restProps}
		{disabled}
	/>
	{#if error}
		<p class="text-sm text-red-500">{error}</p>
	{/if}
</div>
