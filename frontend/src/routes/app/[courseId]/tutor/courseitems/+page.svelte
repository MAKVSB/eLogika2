<script lang="ts">
	import { page } from '$app/state';
	import CourseItems from './CourseItems/CourseItems.svelte';
	import { StudyFormEnum } from '$lib/api_types.js';
	import { m } from '$lib/paraglide/messages.js';
	import CourseitemResultExport from '$lib/components/courseitem-result-export.svelte';

	let { data } = $props();
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-col gap-4">
		<div class="flex flex-row justify-between">
			<h1 class="text-2xl">{m.management_courseitem({ single: 'false' })}</h1>
		</div>
		<CourseItems canGroup={true} courseId={page.params.courseId} mode={StudyFormEnum.FULLTIME}
		></CourseItems>
		<CourseItems canGroup={true} courseId={page.params.courseId} mode={StudyFormEnum.COMBINED}
		></CourseItems>
	</div>
	{#await data.courseItems then courseItemTree}
		<CourseitemResultExport {courseItemTree}></CourseitemResultExport>
	{/await}
</div>
