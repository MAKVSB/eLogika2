<script lang="ts">
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { m } from '$lib/paraglide/messages';
	import TiptapRenderer from '$lib/components/tiptap-renderer/tiptap-renderer.svelte';
	import { page } from '$app/state';

	let { data } = $props();

	$effect(() => {
		if (data.course) {
			data.course.catch((err) => {
				toast.error('Failed to load course info');
			});
		}
	});
</script>

<div class="flex flex-col gap-8">
	{#await data.course}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		{#if staticResourceData && staticResourceData.data}
			<div class="flex flex-col justify-between gap-4">
				<h1 class="text-2xl">
					{m.course()}: <b>{staticResourceData.data.name} ({staticResourceData.data.shortname})</b>
				</h1>
				<h2 class="text-xl">
					{m.academic_year()}:
					<b>{staticResourceData.data.year} - {staticResourceData.data.year + 1}</b>
				</h2>
				<h2 class="text-xl">
					{m.semester()}: <b>{m.semester_enum({ value: staticResourceData.data.semester })}</b>
				</h2>
			</div>
			<div>
				<h2 class="text-xl">
					{m.course_description()}:
				</h2>
				{#if staticResourceData.data.content}
					<TiptapRenderer
						jsonContent={staticResourceData.data.content}
						courseId={page.params.courseId}
						filesToken={staticResourceData.data.filesToken}
					></TiptapRenderer>
				{:else}
					No content to display
				{/if}
			</div>
		{/if}
	{/await}
</div>
