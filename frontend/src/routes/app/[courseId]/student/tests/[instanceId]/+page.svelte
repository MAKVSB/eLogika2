<script lang="ts">
	import { page } from '$app/state';
	import type { TestInstanceDTO } from '$lib/api_types.js';
	import InstanceEditor from '$lib/components/instance-editor/IntanceEditor.svelte';
	import { m } from '$lib/paraglide/messages.js';

	let { data } = $props();

	let loading = $state(true);
	let instanceData: TestInstanceDTO | undefined = $state();

	$effect(() => {
		data.test
			.then((res) => {
				instanceData = res.instanceData;
				instanceData.points = instanceData.points - instanceData.bonusPoints;
				loading = false;
			})
			.catch(() => {});
	});
</script>

<div class="flex flex-row justify-between">
	<h1 class="mb-8 text-2xl">{m.title_test_review()}</h1>
</div>
{#if !loading && instanceData}
	<InstanceEditor {instanceData} editable={false} courseId={page.params.courseId}></InstanceEditor>
{/if}
