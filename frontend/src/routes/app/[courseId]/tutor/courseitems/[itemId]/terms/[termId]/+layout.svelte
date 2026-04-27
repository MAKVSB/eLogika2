<script lang="ts">
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { m } from '$lib/paraglide/messages.js';

	let { data, children } = $props();
</script>

<div class="flex flex-col gap-8">
	{#await data.term}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<h3 class="pb-4 text-2xl">
			{m.management_term({ single: 'true' })}:
			<b>
				{staticResourceData?.data?.name ?? m.management_term_new()}
			</b>
		</h3>
	{/await}
</div>

{@render children()}
