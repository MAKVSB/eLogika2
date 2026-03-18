<script lang="ts">
	import '../app.css';

	import GlobalState from '$lib/shared.svelte';
	import { goto } from '$app/navigation';
	import { Toaster } from '$lib/components/ui/sonner';
	import { ModeWatcher } from 'mode-watcher';
	import { page } from '$app/state';
	import { base } from '$app/paths';
	import { afterNavigate } from '$app/navigation';
	import posthog from 'posthog-js';
	import { browser } from '$app/environment';
	import { onMount } from 'svelte';
	import { API } from '$lib/services/api.svelte';
	import { dev } from '$app/environment';

	let { children } = $props();

	$effect(() => {
		if (GlobalState.loggedUser === null && !page.url.pathname.startsWith(base + '/login')) {
			goto(base + '/login');
		}
	});

	// Internal user tracking
	let lastTrackedPath = '';
	afterNavigate(() => {
		if (dev) {
			console.log('initializing trace tracking');
		}
		const currentPath = page.url.origin + page.url.pathname;

		// Only send the request if the base path has actually changed
		if (currentPath !== lastTrackedPath) {
			API.sendTrackingData(currentPath);
			lastTrackedPath = currentPath;
		}
	});

	onMount(() => {
		if (browser) {
			if (dev) {
				console.log('initializing posthog tracking');
			}
			posthog.init(import.meta.env.VITE_POSTHOG_KEY, {
				api_host: 'https://eu.i.posthog.com',
				defaults: '2026-01-30'
			});
		}
		return;
	});
</script>

<ModeWatcher />
<div class="[--header-height:calc(--spacing(14))]">
	{@render children()}
</div>
<Toaster></Toaster>
