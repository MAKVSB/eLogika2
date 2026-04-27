<script lang="ts">
	import { m } from '$lib/paraglide/messages.js';

	let { data, children } = $props();
</script>

{#await data.courseItem then staticResourceData}
	<h2 class="pb-4 text-2xl">
		{m.management_courseitem({ single: 'true' })}:
		<b>
			{staticResourceData?.data?.name ?? m.management_courseitem_new()}
		</b>
	</h2>
{/await}

{@render children()}
