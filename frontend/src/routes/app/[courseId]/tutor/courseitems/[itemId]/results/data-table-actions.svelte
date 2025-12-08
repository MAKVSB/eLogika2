<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { base } from '$app/paths';

	let {
		testInstanceId,
		activityInstanceId,
		courseItemId,
		testId,
		selected,
		meta
	}: {
		testInstanceId: number | string;
		activityInstanceId: number | string;
		courseItemId: number | string;
		testId: number | string;
		selected: boolean;
		meta: any;
	} = $props();

	function handleActionClick(event: string, params?: any) {
		if ('clickEventHandler' in meta) {
			meta.clickEventHandler(event, 0, params);
		}
	}
</script>

<div class="flex justify-between gap-2">
	{#if testInstanceId}
		<Button variant="outline" class="relative" href="{base}/app/{page.params.courseId}/tutor/courseitems/{courseItemId}/tests/{testId}/instances/{testInstanceId}/">
			<span>{m.view()}</span>
		</Button>
	{/if}
	{#if activityInstanceId}
		<Button variant="outline" class="relative" href="{base}/app/{page.params.courseId}/tutor/courseitems/{courseItemId}/activities/{activityInstanceId}/">
			<span>{m.view()}</span>
		</Button>
	{/if}
	{#if selected}
		<Button variant="destructive" class="relative" onclick={() => handleActionClick('toggleSelect', {
			testInstanceId,
			activityInstanceId,
			courseItemId,
			testId,
		})}>
			{m.result_unselect()}
		</Button>
	{:else}
		<Button variant="success" class="relative" onclick={() => handleActionClick('toggleSelect', {
			testInstanceId,
			activityInstanceId,
			courseItemId,
			testId,
		})}>
			{m.result_select()}
		</Button>
	{/if}
</div>
