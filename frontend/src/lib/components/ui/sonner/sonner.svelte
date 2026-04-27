<script lang="ts">
	import { Toaster as Sonner, type ToasterProps as SonnerProps } from 'svelte-sonner';
	import { mode } from 'mode-watcher';
	import { page } from '$app/state';

	let { ...restProps }: SonnerProps = $props();
</script>

<div>
	<Sonner
		visibleToasts={10}
		closeButton
		duration={7000}
		richColors
		position={page.url.pathname.endsWith('/login') ? 'bottom-right' : 'top-center'}
		expand
		theme={mode.current}
		class="toaster group"
		style="--normal-bg: var(--popover); --normal-text: var(--popover-foreground); --normal-border: var(--border);"
		{...restProps}
	/>
</div>
