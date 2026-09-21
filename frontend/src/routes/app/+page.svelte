<script lang="ts">
	import { goto } from '$app/navigation';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import GlobalState from '$lib/shared.svelte';
	import { resolve } from '$app/paths';
	import { m } from '$lib/paraglide/messages';

	let loaded = $state(false);

	$effect(() => {
		if (GlobalState.loggedUser?.courses[0]) {
			goto(
				resolve(`/app/[courseId]`, {
					courseId: String(GlobalState.loggedUser?.courses[0].id),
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
