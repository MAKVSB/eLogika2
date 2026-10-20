<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import DateField from '$lib/components/ui/date-field/date-field.svelte';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { m } from '$lib/paraglide/messages';
	import type { CalendarDate } from '@internationalized/date';

	let {
		id,
		value = $bindable(),
		locale,
		onRemove,
	}: {
		id: string;
		value: CalendarDate;
		locale: string;
		onRemove: () => void;
	} = $props();
</script>

<div class="flex items-center gap-2">
	<DateField {id} name={id} bind:value {locale}></DateField>
	<Button
		type="button"
		variant="outline"
		size="icon"
		aria-label={m.classes_customdates_remove()}
		onclick={onRemove}
	>
		<Trash2Icon></Trash2Icon>
	</Button>
</div>
