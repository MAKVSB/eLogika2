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
		event?: EventData;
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
	{#each buttonsData as buttonData, bd_i (bd_i)}
		<Button
			disabled={buttonData.disabled}
			variant={buttonData.variant}
			class="relative"
			href={buttonData.href}
			onclick={() => {
				if (buttonData.event) {
					if ('clickEventHandler' in meta) {
						meta.clickEventHandler(
							buttonData.event.name,
							buttonData.event.objectId,
							buttonData.event.data,
						);
					}
				}
			}}
		>
			<span>{m.view()}</span>
		</Button>
	{/each}
</div>
