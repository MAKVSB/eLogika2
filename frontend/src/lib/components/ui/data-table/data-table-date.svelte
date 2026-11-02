<script lang="ts">
	import type { StringDate } from '$lib/api_types';
	import * as Tooltip from '$lib/components/ui/tooltip/index.js';
	import { getLocale } from '$lib/paraglide/runtime';
	import { formatDateTime } from '$lib/utils';

	let {
		dateTime,
		showTime = true,
	}: {
		dateTime?: StringDate;
		showTime?: boolean;
	} = $props();
</script>

{#if dateTime}
	<Tooltip.Provider>
		<Tooltip.Root>
			<Tooltip.Trigger class="w-full text-left">
				<p>
					{formatDateTime(dateTime, getLocale(), {
						dateStyle: 'short',
						timeStyle: showTime ? 'short' : undefined,
					})}
				</p>
			</Tooltip.Trigger>
			<Tooltip.Content class="grid grid-cols-2">
				<p>
					{formatDateTime(dateTime, getLocale())}
				</p>
			</Tooltip.Content>
		</Tooltip.Root>
	</Tooltip.Provider>
{/if}
