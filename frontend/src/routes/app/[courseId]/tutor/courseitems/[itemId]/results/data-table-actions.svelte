<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { resolve } from '$app/paths';

	let {
		testInstanceId,
		activityInstanceId,
		courseItemId,
		testId,
		selected,
		resultId,
		meta,
	}: {
		testInstanceId: number | string;
		activityInstanceId: number | string;
		courseItemId: number | string;
		testId: number | string;
		selected: boolean;
		resultId: number;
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
		<Button
			variant="outline"
			class="relative"
			href={resolve(
				'/app/[courseId]/tutor/courseitems/[itemId]/tests/[testId]/instances/[instanceId]',
				{
					courseId: String(page.params.courseId),
					itemId: String(courseItemId),
					testId: String(testId),
					instanceId: String(testInstanceId),
				},
			)}
		>
			<span>{m.view()}</span>
		</Button>
	{/if}
	{#if activityInstanceId}
		<Button
			variant="outline"
			class="relative"
			href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/activities/[instanceId]', {
				courseId: String(page.params.courseId),
				itemId: String(courseItemId),
				instanceId: String(activityInstanceId),
			})}
		>
			<span>{m.view()}</span>
		</Button>
	{/if}
	<Button
		variant={selected ? 'destructive' : 'success'}
		class="relative"
		onclick={() =>
			handleActionClick('toggleSelect', {
				courseItemId,
				resultId,
			})}
	>
		{#if selected}
			{m.result_unselect()}
		{:else}
			{m.result_select()}
		{/if}
	</Button>
</div>
