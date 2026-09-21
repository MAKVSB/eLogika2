<script lang="ts">
	import { ChevronsDownIcon, ChevronsRightIcon } from '@lucide/svelte';
	import { Button } from '../ui/button';
	import * as Collapsible from '../ui/collapsible';
	import { CourseUserRoleEnum, type FileDTO } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { API } from '$lib/services/api.svelte';
	import GlobalState from '$lib/shared.svelte';

	let {
		instanceId,
		open = $bindable(false),
		recognizerFiles,
	}: {
		instanceId: number;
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
			{#each recognizerFiles as recognizerFile (recognizerFile.id)}
				<img
					src={import.meta.env.VITE_API_URL + '/api/v2/files/' + recognizerFile.storedName}
					alt={m.testinstance_editor_recognizer_notfound()}
					class="my-4 max-h-[40rem]"
				/>
			{/each}
		</div>
		{#if GlobalState.activeRole == CourseUserRoleEnum.STUDENT}
			<Button
				onclick={() => {
					API.request(`/api/v2/tests/${instanceId}/recognizererror`, { method: 'POST' });
				}}
			>
				{m.testinstance_recognizer_report()}
			</Button>
		{/if}
	</Collapsible.Content>
</Collapsible.Root>
