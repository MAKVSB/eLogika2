<script lang="ts">
	import { goto } from '$app/navigation';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { authStore, courseStore } from '$lib/stores';
	import { resolve } from '$app/paths';
	import { m } from '$lib/paraglide/messages';

	let loaded = $state(false);

	$effect(() => {
		// Prefer the resolved active course (remembered last course / current academic
		// year) instead of blindly jumping to the first course of the user.
		const courseId = courseStore.activeCourse?.id ?? authStore.loggedUser?.courses[0]?.id;

		if (courseId) {
			goto(
				resolve(`/app/[courseId]`, {
					courseId: String(courseId),
				}),
			);
		} else {
			loaded = true;
		}
	});
</script>

{#if !loaded}
	<Pageloader></Pageloader>
{:else}
	<div class="flex flex-col gap-4">
		<h1 class="text-2xl">
			{m.dash_no_course()}
		</h1>
		<h2 class="text-xl">
			{m.dash_no_course_desc()}
		</h2>
	</div>
{/if}
