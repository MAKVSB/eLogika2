<script lang="ts">
	import type { StringDate } from '$lib/api_types';
	import * as Tooltip from '$lib/components/ui/tooltip/index.js';
	import { getLocale } from '$lib/paraglide/runtime';
	import { formatDateTime } from '$lib/utils';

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
					{formatDateTime(start, getLocale(), {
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
					{formatDateTime(end, getLocale(), {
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
					{formatDateTime(start, getLocale())}
				{:else}
					-
				{/if}
			</p>
			&nbsp;
			<p>
				{showLabel ? 'To' : ''}
				{#if end}
					{formatDateTime(end, getLocale())}
				{:else}
					-
				{/if}
			</p>
		</Tooltip.Content>
	</Tooltip.Root>
</Tooltip.Provider>
