<script lang="ts">
	import { page } from '$app/state';
	import { type TestInstanceGetRRWEBResponse } from '$lib/api_types';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { m } from '$lib/paraglide/messages';
	import { API } from '$lib/services/api.svelte';
	import rrwebPlayer from 'rrweb-player';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';

	let {
		sessionToken,
	}: {
		sessionToken: string;
	} = $props();

	let player = $state<rrwebPlayer | undefined>(undefined);
	let playerElementWidth = $state(0);

	$effect(() => {
		if (player && playerElementWidth) {
			playerElement.width = playerElementWidth;
			player.$set({
				width: playerElementWidth,
				// height: 100
			});
			player.triggerResize();
		}
	});

	let loading = $state(true);
	let playerElement: any = $state();
	let events: any[] = $state([]);
	onMount(() => {
		API.request<null, TestInstanceGetRRWEBResponse>(
			`/api/v2/courses/${page.params.courseId}/tests/${page.params.itemId}/instance/${page.params.instanceId}/rrweb/${sessionToken}`,
		)
			.then(async (res) => {
				events = res.events;
				if (!events || events.length <= 5) {
					return;
				}
				player = new rrwebPlayer({
					target: playerElement,
					props: {
						events,
						autoPlay: false,
						speedOption: [1, 2, 4],
						width: playerElementWidth,
					},
				});
				const replayer = player.getReplayer();
				replayer.config.showWarning = false;
				replayer.on('custom-event', (event: any) => {
					console.log($state.snapshot(event.data));
					toast.warning(m.test_instance_event_type_enum({ value: event.data.tag }), {
						position: 'bottom-right',
					});
				});
			})
			.catch(() => {})
			.finally(() => {
				loading = false;
			});
	});
</script>

<div class="h-fit w-full overflow-hidden">
	{#if loading}
		<Pageloader></Pageloader>
	{:else if events == null || events.length < 5}
		Not enough data available for visualisation
	{/if}
	<div
		id="rrweb-player"
		bind:this={playerElement}
		bind:clientWidth={playerElementWidth}
		class={loading ? 'hidden' : ''}
	></div>
</div>
