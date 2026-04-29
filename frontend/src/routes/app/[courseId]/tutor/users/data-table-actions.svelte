<script lang="ts">
	import { base } from '$app/paths';
	import { page } from '$app/state';
	import { CourseUserRoleEnum } from '$lib/api_types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages';
	import GlobalState from '$lib/shared.svelte';

	let {
		id,
		meta,
		login
	}: {
		id: number | string;
		meta: any;
		login: string;
	} = $props();

	function remove() {
		if ('clickEventHandler' in meta) {
			meta.clickEventHandler(id);
		}
	}
</script>

<div class="flex justify-between gap-2">
	<Button
		variant="outline"
		class="relative"
		href="{base}/app/{page.params
			.courseId}/tutor/emails/0?email_default_type=USER&email_default_login={login}"
	>
		<span>{m.class_btn_contant()}</span>
	</Button>
	{#if GlobalState.activeRole == CourseUserRoleEnum.ADMIN}
		<Button variant="outline" onclick={() => remove()}>{m.remove()}</Button>
	{/if}
</div>
