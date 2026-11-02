<script lang="ts">
	import type { QuestionCreatedByDTO, StringDate } from '$lib/api_types';
	import * as Tooltip from '$lib/components/ui/tooltip/index.js';
	import { getLocale } from '$lib/paraglide/runtime';
	import { displayUserName, formatDateTime } from '$lib/utils';

	let {
		user,
		time,
	}: {
		user?: QuestionCreatedByDTO;
		time?: StringDate;
	} = $props();
</script>

{#if user && time}
	<Tooltip.Provider>
		<Tooltip.Root>
			<Tooltip.Trigger>
				{displayUserName(user)}
			</Tooltip.Trigger>
			<Tooltip.Content class="grid grid-cols-2">
				<p>
					{displayUserName(user)}
				</p>
				({formatDateTime(time, getLocale())})
			</Tooltip.Content>
		</Tooltip.Root>
	</Tooltip.Provider>
{/if}
