<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { CourseUserRoleEnum } from '$lib/api_types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages';
	import GlobalState from '$lib/shared.svelte';

	let {
		id,
		meta,
		login,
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
		href={resolve(
			`/app/[courseId]/tutor/emails/[id]?email_default_type=USER&email_default_login=${login}`,
			{
				courseId: String(page.params.courseId),
				id: '0',
			},
		)}
	>
		<span>{m.class_btn_contant()}</span>
	</Button>
	{#if GlobalState.activeRole == CourseUserRoleEnum.ADMIN}
		<Button variant="outline" onclick={() => remove()}>{m.remove()}</Button>
	{/if}
</div>
