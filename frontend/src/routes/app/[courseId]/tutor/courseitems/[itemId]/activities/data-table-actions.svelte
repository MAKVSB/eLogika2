<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { resolve } from '$app/paths';

	let {
		id,
		meta,
	}: {
		id: number | string;
		meta: any;
	} = $props();

	function handleActionClick(event: string, params?: any) {
		if ('clickEventHandler' in meta) {
			meta.clickEventHandler(event, id, params);
		}
	}
</script>

<div class="flex justify-between gap-2">
	<Button
		variant="outline"
		class="relative"
		href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/activities/[instanceId]', {
			courseId: String(page.params.courseId),
			itemId: String(page.params.itemId),
			instanceId: String(id),
		})}
	>
		<span>Edit</span>
	</Button>
	<Button variant="destructive" class="relative" onclick={() => handleActionClick('delete')}>
		<span>{m.delete()}</span>
	</Button>
</div>
