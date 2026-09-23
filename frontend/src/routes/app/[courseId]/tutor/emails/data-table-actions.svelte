<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { resolve } from '$app/paths';

	let {
		id,
	}: {
		id: number | string;
	} = $props();
</script>

<div class="flex justify-between gap-2">
	<Button
		variant="outline"
		class="relative"
		href={resolve('/app/[courseId]/tutor/emails/[id]', {
			courseId: String(page.params.courseId),
			id: String(id),
		})}
	>
		<span>{m.view()}</span>
	</Button>
</div>
