<script lang="ts">
	import type { StringDate } from '$lib/api_types';
	import * as Tooltip from '$lib/components/ui/tooltip/index.js';
	import { getLocale } from '$lib/paraglide/runtime';

	let {
		start,
		end,
		showTime = true,
		showLabel = false,
	}: {
		start?: StringDate;
		end?: StringDate;
		showTime?: boolean;
		showLabel?: boolean;
	} = $props();
</script>

<Tooltip.Provider>
	<Tooltip.Root>
		<Tooltip.Trigger class="w-full text-left">
			<p>
				{showLabel ? 'From' : ''}
				{#if start}
					{new Date(start).toLocaleString(getLocale(), {
						dateStyle: 'short',
						timeStyle: showTime ? 'short' : undefined,
					})}
				{:else}
					-
				{/if}
			</p>
			<p>
				{showLabel ? ', To' : ''}
				{#if end}
					{new Date(end).toLocaleString(getLocale(), {
						dateStyle: 'short',
						timeStyle: showTime ? 'short' : undefined,
					})}
				{:else}
					-
				{/if}
			</p>
		</Tooltip.Trigger>
		<Tooltip.Content class="grid grid-cols-2">
			<p>
				{showLabel ? 'From' : ''}
				{#if start}
					{new Date(start).toLocaleString(getLocale())}
				{:else}
					-
				{/if}
			</p>
			&nbsp;
			<p>
				{showLabel ? 'To' : ''}
				{#if end}
					{new Date(end).toLocaleString(getLocale())}
				{:else}
					-
				{/if}
			</p>
		</Tooltip.Content>
	</Tooltip.Root>
</Tooltip.Provider>
