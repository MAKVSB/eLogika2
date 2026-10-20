<script lang="ts" module>
	import type { CalendarDate } from '@internationalized/date';

	export type CustomDateRowData = { id: number; value: CalendarDate };
</script>

<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Label } from '$lib/components/ui/label';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import { m } from '$lib/paraglide/messages';
	import CustomDateRow from './CustomDateRow.svelte';

	let {
		rows,
		locale,
		error,
		onAdd,
		onRemove,
	}: {
		rows: CustomDateRowData[];
		locale: string;
		error?: string;
		onAdd: () => void;
		onRemove: (id: number) => void;
	} = $props();
</script>

<div class="flex flex-col gap-2">
	<Label>{m.classes_customdates()}</Label>
	<div class="flex flex-col gap-2">
		{#each rows as row (row.id)}
			<CustomDateRow
				id={`customDates-${row.id}`}
				bind:value={row.value}
				{locale}
				onRemove={() => onRemove(row.id)}
			></CustomDateRow>
		{/each}
	</div>
	<Button type="button" variant="outline" class="w-fit" onclick={onAdd}>
		<PlusIcon></PlusIcon>
		{m.classes_customdates_add()}
	</Button>
	{#if error}
		<p class="text-sm text-red-500">{error}</p>
	{/if}
</div>
