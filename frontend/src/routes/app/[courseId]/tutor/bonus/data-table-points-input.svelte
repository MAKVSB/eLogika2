<script lang="ts">
	import * as Form from '$lib/components/ui/form';
	import { z } from 'zod/v4';

	let {
		id,
		initialValue,
		meta,
	}: {
		id: number | string;
		initialValue: number;
		meta: any;
	} = $props();

	let value = $state(initialValue);
	let error = $derived.by<string>(() => {
		const result = z.number().safeParse(value);
		if (!result.success) {
			return result.error.issues[0].message;
		}
		return '';
	});

	function updatePoints() {
		if ('clickEventHandler' in meta) {
			meta.clickEventHandler('pointsAssign', id, value);
		}
	}
</script>

<div class="flex justify-between gap-2">
	<Form.TextInput
		id="numberInput{id}"
		name="numberInput{id}"
		type="number"
		step="0.01"
		bind:value
		{error}
		onchange={() => {
			updatePoints();
		}}
	></Form.TextInput>
</div>
