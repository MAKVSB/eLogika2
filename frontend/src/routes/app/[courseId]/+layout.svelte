<script lang="ts">
	import { authStore, courseStore } from '$lib/stores';
	import { Announcements } from '$lib/components/ui/announcements';

	let { children, params } = $props();

	// The access check itself lives in `+layout.ts`, which raises the global 403 page.
	// Here we only keep the active course in sync with the course id in the URL.
	$effect(() => {
		if (
			params.courseId &&
			courseStore.activeCourse &&
			courseStore.activeCourse.id != Number(params.courseId)
		) {
			const findCourse = courseStore.availableCourses.find((c) => c.id == Number(params.courseId));
			if (findCourse) {
				courseStore.activeCourse = findCourse;
			}
		}
	});
</script>

{#if courseStore.activeCourse}
	<Announcements
		courseId={Number(params.courseId ?? 0)}
		announcements={courseStore.activeCourse.announcements}
		userId={authStore.loggedUser?.id ?? 0}
	></Announcements>
{/if}
{@render children()}
