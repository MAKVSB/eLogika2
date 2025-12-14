<script lang="ts">
	import {
		type TestInstanceDTO
	} from '$lib/api_types.js';
	import * as Tabs from '$lib/components/ui/tabs';
	import { m } from '$lib/paraglide/messages';
	import InstanceEditor from './InstanceEditor.svelte';
	import InstanceEvents from './InstanceEvents.svelte';

	let { data } = $props();

	let loading = $state(true);
	let instanceData: TestInstanceDTO | undefined = $state();

	$effect(() => {
		data.test
			.then((res) => {
				instanceData = res.instanceData;
				instanceData.points = instanceData.points- instanceData.bonusPoints; 
				loading = false;
			})
			.catch(() => {});
	});
</script>

<div class="flex flex-row justify-between">
	<h1 class="mb-8 text-2xl">Test instance edit</h1>
</div>
{#if !loading && instanceData}
	<Tabs.Root value="instanceEditor">
		<Tabs.List>
			<Tabs.Trigger value="instanceEditor">{m.testinstance_tabs_text()}</Tabs.Trigger>
			<Tabs.Trigger value="events">{m.testinstance_tabs_events()}</Tabs.Trigger>
		</Tabs.List>
		<Tabs.Content value="instanceEditor" class="p-4">
			<InstanceEditor {instanceData} editable={true}></InstanceEditor>
		</Tabs.Content>
		<Tabs.Content value="events" class="p-4">
			<InstanceEvents></InstanceEvents>
		</Tabs.Content>
		<Tabs.List direction="up">
			<Tabs.Trigger value="instanceEditor" direction="up">{m.testinstance_tabs_text()}</Tabs.Trigger>
			<Tabs.Trigger value="events" direction="up">{m.testinstance_tabs_events()}</Tabs.Trigger>
		</Tabs.List>
	</Tabs.Root>
{/if}
