<script lang="ts">
	import * as Collapsible from '$lib/components/ui/collapsible';
	import SessionPlayer from './SessionPlayer.svelte';
	import { ChevronsDownIcon, ChevronsRightIcon } from '@lucide/svelte';

	let {
		sessionToken,
	}: {
		sessionToken: string;
	} = $props();

	let open = $state(false);
</script>

<div class="flex flex-col gap-4">
	<Collapsible.Root class="rounded-2xl border p-4" bind:open>
		<Collapsible.Trigger class="flex gap-4 font-bold">
			{#if open}
				<ChevronsDownIcon />
			{:else}
				<ChevronsRightIcon />
			{/if}
			{sessionToken}
		</Collapsible.Trigger>
		<Collapsible.Content>
			{#if open}
				<SessionPlayer {sessionToken}></SessionPlayer>
			{/if}
		</Collapsible.Content>
	</Collapsible.Root>
</div>
