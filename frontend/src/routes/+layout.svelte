<script lang="ts">
	import '../app.css';

	import { authStore } from '$lib/stores';
	import { goto } from '$app/navigation';
	import { Toaster } from '$lib/components/ui/sonner';
	import { ModeWatcher } from 'mode-watcher';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { afterNavigate } from '$app/navigation';
	import { initPosthog } from '$lib/posthog';
	import { browser } from '$app/environment';
	import { onMount } from 'svelte';
	import { API } from '$lib/services/api.svelte';
	import { dev } from '$app/environment';

	let { children } = $props();

	$effect(() => {
		if (authStore.loggedUser === null && !page.url.pathname.startsWith(resolve('/login'))) {
			goto(resolve('/login'));
		}
	});

	// Internal user tracking
	let lastTrackedPath = '';
	afterNavigate(() => {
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
				console.log('skipping posthog tracking');
			} else {
				initPosthog({
					defaults: '2026-01-30',
					loaded: (ph) => {
						if (dev) ph.debug(); // Useful for seeing events in the console
					},
					prepare_external_dependency_script: (script) => {
						script.nonce = page.data.nonce;
						return script;
					},
					prepare_external_dependency_stylesheet: (stylesheet) => {
						stylesheet.nonce = page.data.nonce;
						return stylesheet;
					},
					autocapture: false,
				});
			}
		}
		return;
	});
</script>

<ModeWatcher />
<div class="[--header-height:calc(--spacing(14))]">
	{@render children()}
</div>
<Toaster></Toaster>
