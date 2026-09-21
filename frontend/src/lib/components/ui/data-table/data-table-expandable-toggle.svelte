<script lang="ts">
	import ChevronsDownIcon from '@lucide/svelte/icons/chevrons-down';
	import ChevronsRightIcon from '@lucide/svelte/icons/chevrons-right';
	import { Button } from '../button';
	import type { Row } from '@tanstack/table-core';

	let {
		row,
		index,
	}: {
		row: Row<any>;
		index?: string;
	} = $props();
</script>

<div class="align-center flex items-center justify-between gap-2">
	{index}
	<Button variant="outline" onclick={row.getToggleExpandedHandler()}>
		{#if row.getIsExpanded()}
			<ChevronsDownIcon />
		{:else}
			<ChevronsRightIcon />
		{/if}
	</Button>
</div>
