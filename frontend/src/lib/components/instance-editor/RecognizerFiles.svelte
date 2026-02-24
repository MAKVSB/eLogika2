<script lang="ts">
	import { ChevronsDownIcon, ChevronsRightIcon } from '@lucide/svelte';
	import { Button } from '../ui/button';
	import * as Collapsible from '../ui/collapsible';
	import type { FileDTO } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';

	let {
		open = $bindable(false),
		recognizerFiles
	}: {
		open?: boolean;
		recognizerFiles: FileDTO[];
	} = $props();
</script>

<Collapsible.Root bind:open>
	<Collapsible.Trigger>
		<Button variant="default">
			{#if open}
				<ChevronsDownIcon />
			{:else}
				<ChevronsRightIcon />
			{/if}
			{m.testinstance_editor_recognizer_toggle({ open: String(open) })}
		</Button>
	</Collapsible.Trigger>
	<Collapsible.Content class="ml-4 pt-4">
		<div class="flex gap-4 overflow-x-scroll">
			{#each recognizerFiles as recognizerFile}
				<img
					src={import.meta.env.VITE_API_URL + '/api/v2/files/' + recognizerFile.storedName}
					alt="Test answer sheet"
					style="height: 40rem"
					class="my-4 max-h-[40rem]"
				/>
			{/each}
		</div>
	</Collapsible.Content>
</Collapsible.Root>
