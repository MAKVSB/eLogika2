<script lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';
	import { Label } from '../label';
	import type { WithElementRef } from 'bits-ui';
	import Checkbox from '../checkbox/checkbox.svelte';
	import { cn } from '$lib/utils';
	import type { ErrorObject } from './types';
	import { CircleQuestionMark } from '@lucide/svelte';
	import * as Tooltip from '$lib/components/ui/tooltip';

	let {
		ref = $bindable(null),
		name,
		title,
		disabled,
		tooltip,
		id,
		class: className,
		innerClass,
		type = 'text',
		required = false,
		value = $bindable(false),
		error = $bindable(''),
		wide = false,
		inline = false,
		...restProps
	}: {
		title?: string;
		name: string;
		id: string;
		type?: string;
		class?: string;
		innerClass?: string;
		required?: boolean;
		disabled?: boolean;
		value: boolean;
		error: string | ErrorObject;
		tooltip?: string;
		wide?: boolean;
		inline?: boolean;
	} & WithElementRef<HTMLAttributes<HTMLElement>> = $props();
</script>

<div class={cn('flex gap-2', inline ? 'flex-row' : 'flex-col', className, wide ? 'w-full' : '')}>
	{#if title}
		<Label for={id}>
			{title}
			{required ? '*' : ''}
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
		</Label>
	{/if}
	<Checkbox
		class={cn('h-9 w-full rounded-md', wide ? 'w-full' : 'w-9', innerClass)}
		{id}
		bind:checked={value}
		{required}
		{disabled}
		{...restProps}
	/>
	{#if error}
		<p class="text-sm text-red-500">{error}</p>
	{/if}
</div>
