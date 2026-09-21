<script lang="ts">
	import { goto } from '$app/navigation';
	import GlobalState from '$lib/shared.svelte';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { Announcements } from '$lib/components/ui/announcements';

	let { children, params } = $props();

	let valid = $derived.by(() => {
		const courseId = Number(params.courseId);
		if (!isNaN(courseId)) {
			const found = GlobalState.loggedUser?.courses.find((course) => course.id == courseId);
			if (found) {
				return true;
			}
		}
		toast.error('Missing permissions to access course');
		console.log('Transfering 16');
		goto(resolve('/app/'));
		return false;
	});

	$effect(() => {
		if (
			params.courseId &&
			GlobalState.activeCourse &&
			GlobalState.activeCourse.id != Number(params.courseId)
		) {
			const findCourse = GlobalState.availableCourses.find((c) => c.id == Number(params.courseId));
			if (findCourse) {
				GlobalState.activeCourse = findCourse;
			}
		}
	});
</script>

{#if valid}
	{#if GlobalState.activeCourse}
		<Announcements
			courseId={Number(params.courseId ?? 0)}
			announcements={GlobalState.activeCourse.announcements}
			userId={GlobalState.loggedUser?.id ?? 0}
		></Announcements>
	{/if}
	{@render children()}
{/if}
