<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import GlobalState from '$lib/shared.svelte';
	import { toast } from 'svelte-sonner';
	import { base } from '$app/paths';
	import { Announcements } from '$lib/components/ui/announcements';

	let { children } = $props();

	let valid = $derived.by(() => {
		const courseId = Number(page.params.courseId);
		if (!isNaN(courseId)) {
			const found = GlobalState.loggedUser?.courses.find((course) => course.id == courseId);
			if (found) {
				return true;
			}
		}
		toast.error('Missing permissions to access course');
		console.log('Transfering 16');
		goto(base + '/app/');
		return false;
	});

	$effect(() => {
		if (
			GlobalState.activeCourse &&
			page.params.courseId &&
			GlobalState.activeCourse.id != Number(page.params.courseId)
		) {
			const findCourse = GlobalState.availableCourses.find(
				(c) => c.id == Number(page.params.courseId)
			);
			if (findCourse) {
				GlobalState.activeCourse = findCourse;
			}
		}
	});
</script>

{#if valid}
	{#if GlobalState.activeCourse}
		<Announcements
			courseId={Number(page.params.courseId ?? 0)}
			announcements={GlobalState.activeCourse.announcements}
			userId={GlobalState.loggedUser?.id ?? 0}
		></Announcements>
	{/if}
	{@render children()}
{/if}
