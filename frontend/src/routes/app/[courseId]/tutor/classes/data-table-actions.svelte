<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages';
	import { base } from '$app/paths';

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
		href="{base}/app/{page.params.courseId}/tutor/classes/{id}"
	>
		<span>{m.edit()}</span>
	</Button>
	<Button
		variant="outline"
		class="relative"
		href="{base}/app/{page.params.courseId}/tutor/classes/{id}/students"
	>
		<span>{m.class_btn_students()}</span>
	</Button>
	<Button
		variant="outline"
		class="relative"
		href="{base}/app/{page.params
			.courseId}/tutor/emails/0?email_default_type=CLASS&email_default_class={id}"
	>
		<span>{m.class_btn_contant()}</span>
	</Button>
	<Button variant="destructive" class="relative" onclick={() => handleActionClick('delete')}>
		<span>{m.delete()}</span>
	</Button>
</div>
