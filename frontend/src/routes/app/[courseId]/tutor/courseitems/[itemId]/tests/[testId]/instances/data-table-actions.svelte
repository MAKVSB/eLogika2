<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';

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
		href={resolve(
			`/app/[courseId]/tutor/courseitems/[itemId]/tests/[testId]/instances/[instanceId]`,
			{
				courseId: String(page.params.courseId),
				itemId: String(page.params.itemId),
				testId: String(page.params.testId),
				instanceId: String(id),
			},
		)}
	>
		<span>{m.edit()}</span>
	</Button>
	<Button variant="outline" class="relative" onclick={() => handleActionClick('print')}>
		<span>{m.print()}</span>
	</Button>
	<Button variant="destructive" class="relative" onclick={() => handleActionClick('delete')}>
		<span>{m.delete()}</span>
	</Button>
</div>
