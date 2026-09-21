<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { resolve } from '$app/paths';

	let {
		id,
		courseItemId,
		meta,
	}: {
		id: number | string;
		courseItemId: number | string;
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
		href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/terms/[termId]', {
			courseId: String(page.params.courseId),
			itemId: String(courseItemId),
			termId: String(id),
		})}
	>
		<span>{m.edit()}</span>
	</Button>

	<Button
		variant="outline"
		class="relative"
		href={resolve(`/app/[courseId]/tutor/courseitems/[itemId]/terms/[termId]?duplicate=${id}`, {
			courseId: String(page.params.courseId),
			itemId: String(courseItemId),
			termId: '0',
		})}
	>
		<span>{m.duplicate()}</span>
	</Button>

	<Button
		variant="outline"
		class="relative"
		href={resolve(`/app/[courseId]/tutor/courseitems/[itemId]/terms/[termId]/students`, {
			courseId: String(page.params.courseId),
			itemId: String(courseItemId),
			termId: String(id),
		})}
	>
		<span>{m.term_signed_students()}</span>
	</Button>

	<Button
		variant="destructive"
		class="relative"
		onclick={() => {
			handleActionClick('delete');
		}}
	>
		<span>{m.delete()}</span>
	</Button>
</div>
