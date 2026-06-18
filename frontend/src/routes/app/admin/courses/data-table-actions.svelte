<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { base } from '$app/paths';

	let { id, meta }: { id: number | string; meta: any } = $props();

	function handleActionClick(event: string, params?: any) {
		if ('clickEventHandler' in meta) {
			meta.clickEventHandler(event, id, params);
		}
	}
</script>

<div class="flex justify-between gap-2">
	<Button variant="outline" class="relative" href="{base}/app/{id}/tutor/course">
		<span>{m.edit()}</span>
	</Button>

	<Button variant="outline" class="relative" href="{base}/app/admin/courses/{id}/clone">
		<span>{m.clone()}</span>
	</Button>

	<Button variant="destructive" class="relative" onclick={() => handleActionClick('delete')}>
		<span>{m.delete()}</span>
	</Button>
</div>
