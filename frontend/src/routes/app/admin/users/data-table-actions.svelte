<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages';
	import { resolve } from '$app/paths';

	let { id }: { id: number | string } = $props();
</script>

<div class="flex justify-between gap-2">
	<Button
		variant="outline"
		class="relative"
		href={resolve('/app/admin/users/[id]', {
			id: String(id),
		})}
	>
		<span>{m.edit()}</span>
	</Button>
</div>
