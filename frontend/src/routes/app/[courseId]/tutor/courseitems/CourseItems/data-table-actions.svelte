<script lang="ts">
	import { page } from '$app/state';
	import { CourseItemTypeEnum } from '$lib/api_types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { resolve } from '$app/paths';

	let {
		id,
		meta,
		type,
		editable,
		managable,
	}: {
		id: number | string;
		meta: any;
		type: CourseItemTypeEnum;
		editable: boolean;
		managable: boolean;
	} = $props();

	function handleActionClick(event: string, params?: any) {
		if ('clickEventHandler' in meta) {
			meta.clickEventHandler(event, id, params);
		}
	}
</script>

<div class="flex justify-start gap-2">
	<Button
		variant="outline"
		class="relative"
		href={resolve('/app/[courseId]/tutor/courseitems/[itemId]', {
			courseId: String(page.params.courseId),
			itemId: String(page.params.courseId),
		})}
	>
		<span>{m.settings()}</span>
	</Button>

	<Button
		variant="outline"
		class="relative"
		href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/terms', {
			courseId: String(page.params.courseId),
			itemId: String(id),
		})}
		disabled={!managable}
	>
		<span>{m.course_item_terms()}</span>
	</Button>

	<Button
		variant="outline"
		class="relative"
		href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/results', {
			courseId: String(page.params.courseId),
			itemId: String(id),
		})}
		disabled={!managable}
	>
		<span>{m.course_item_results()}</span>
	</Button>

	{#if type == CourseItemTypeEnum.TEST}
		<Button
			variant="outline"
			class="relative"
			href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/tests', {
				courseId: String(page.params.courseId),
				itemId: String(id),
			})}
			disabled={!managable}
		>
			<span>{m.courseitem_test_generated()}</span>
		</Button>
	{:else if type == CourseItemTypeEnum.ACTIVITY}
		<Button
			variant="outline"
			class="relative"
			href={resolve('/app/[courseId]/tutor/courseitems/[itemId]/activities', {
				courseId: String(page.params.courseId),
				itemId: String(id),
			})}
			disabled={!managable}
		>
			<span>{m.courseitem_activity_submissions()}</span>
		</Button>
	{/if}
	<div class="flex-1"></div>
	{#if editable}
		<Button variant="destructive" class="relative" onclick={() => handleActionClick('delete')}>
			<span>{m.delete()}</span>
		</Button>
	{:else}
		<div></div>
	{/if}
</div>
