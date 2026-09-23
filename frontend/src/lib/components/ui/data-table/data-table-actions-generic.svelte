<script lang="ts">
	import { Button, type ButtonVariant } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';

	interface EventData {
		name: string;
		objectId: number | string;
		data: string;
	}

	interface ButtonData {
		disabled?: boolean;
		variant: ButtonVariant;
		href?: string;
		fn?: EventData;
	}

	let {
		buttonsData,
		meta,
	}: {
		buttonsData: ButtonData[];
		meta: any;
	} = $props();
</script>

<div class="flex justify-between gap-2">
	{#each buttonsData as { href, ...restButtonData }, bd_i (bd_i)}
		<Button
			disabled={restButtonData.disabled}
			variant={restButtonData.variant}
			class="relative"
			{href}
			onclick={() => {
				if (restButtonData.fn) {
					if ('clickEventHandler' in meta) {
						meta.clickEventHandler(
							restButtonData.fn.name,
							restButtonData.fn.objectId,
							restButtonData.fn.data,
						);
					}
				}
			}}
		>
			<span>{m.view()}</span>
		</Button>
	{/each}
</div>
