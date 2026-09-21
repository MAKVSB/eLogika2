<script lang="ts">
	import { page } from '$app/state';
	import { CourseItemTypeEnum } from '$lib/api_types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages.js';
	import { base } from '$app/paths';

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
		href="{base}/app/{page.params.courseId}/tutor/courseitems/{id}"
	>
		<span>{m.settings()}</span>
	</Button>

	<Button
		variant="outline"
		class="relative"
		href="{base}/app/{page.params.courseId}/tutor/courseitems/{id}/terms"
		disabled={!managable}
	>
		<span>{m.course_item_terms()}</span>
	</Button>

	<Button
		variant="outline"
		class="relative"
		href="{base}/app/{page.params.courseId}/tutor/courseitems/{id}/results"
		disabled={!managable}
	>
		<span>{m.course_item_results()}</span>
	</Button>

	{#if type == CourseItemTypeEnum.TEST}
		<Button
			variant="outline"
			class="relative"
			href="{base}/app/{page.params.courseId}/tutor/courseitems/{id}/tests"
			disabled={!managable}
		>
			<span>{m.courseitem_test_generated()}</span>
		</Button>
	{:else if type == CourseItemTypeEnum.ACTIVITY}
		<Button
			variant="outline"
			class="relative"
			href="{base}/app/{page.params.courseId}/tutor/courseitems/{id}/activities"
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
