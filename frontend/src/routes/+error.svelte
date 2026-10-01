<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import AppHeader from '$lib/components/app-header.svelte';
	import AppSidebar from '$lib/components/app-sidebar.svelte';
	import ErrorArt from '$lib/components/error-art.svelte';
	import { getErrorCopy, getErrorKind, getErrorLabels } from '$lib/errors/error-pages';
	import { getLocale } from '$lib/paraglide/runtime';
	import { authStore, courseStore } from '$lib/stores';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import BookOpenIcon from '@lucide/svelte/icons/book-open';
	import HouseIcon from '@lucide/svelte/icons/house';
	import LayoutDashboardIcon from '@lucide/svelte/icons/layout-dashboard';
	import LogInIcon from '@lucide/svelte/icons/log-in';
	import RotateCwIcon from '@lucide/svelte/icons/rotate-cw';

	const status = $derived(page.status);
	const kind = $derived(getErrorKind(page.status));
	const errorMessage = $derived(page.error?.message);

	const locale = getLocale();
	const copy = $derived(getErrorCopy(kind, locale));
	const labels = getErrorLabels(locale);

	const isLoggedIn = $derived(!!authStore.loggedUser);
	const courseId = $derived(courseStore.activeCourse?.id);

	// The raw message is only interesting when we have no localized copy for the status.
	const showDetail = $derived(kind === 'serverError' || kind === 'generic');

	function reload() {
		window.location.reload();
	}
</script>

<div class="min-h-svh [--header-height:calc(--spacing(14))]">
	<Sidebar.Provider class="flex flex-col">
		<AppHeader />
		<div class="flex flex-1">
			{#if isLoggedIn}
				<AppSidebar />
			{/if}
			<Sidebar.Inset>
				<div class="flex flex-1 items-center justify-center p-4 sm:p-8">
					<div class="flex w-full max-w-2xl flex-col items-center gap-6">
						<ErrorArt {kind} />

						<div class="flex flex-col items-center gap-2 text-center">
							<div
								class="text-muted-foreground flex items-center gap-2 font-mono text-xs tracking-widest uppercase"
							>
								<span class="bg-destructive/10 text-destructive rounded-full px-2 py-0.5">
									{status}
								</span>
								<span>{labels.statusLabel}</span>
							</div>
							<h1 class="text-3xl font-bold tracking-tight sm:text-4xl">{copy.title}</h1>
							<p class="text-muted-foreground max-w-prose">{copy.subtitle}</p>
						</div>

						<div class="bg-muted/30 w-full rounded-xl border p-4 text-start sm:p-5">
							<h2 class="text-muted-foreground mb-3 font-mono text-[11px] tracking-wider uppercase">
								{labels.nextStepsLabel}
							</h2>
							<ol class="flex flex-col gap-3">
								{#each copy.nextSteps as step, i (i)}
									<li class="flex gap-3 text-sm">
										<span
											class="bg-primary/10 text-primary mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full font-mono text-[11px]"
										>
											{i + 1}
										</span>
										<span>{step}</span>
									</li>
								{/each}
							</ol>
						</div>

						{#if showDetail && errorMessage}
							<pre
								class="bg-muted/60 text-muted-foreground max-w-full overflow-x-auto rounded-lg px-4 py-3 font-mono text-xs whitespace-pre-wrap">{errorMessage}</pre>
						{/if}

						<div class="flex flex-wrap items-center justify-center gap-2">
							{#if isLoggedIn}
								{#if courseId}
									<Button
										onclick={() => goto(resolve('/app/[courseId]', { courseId: String(courseId) }))}
									>
										<BookOpenIcon />
										{labels.goToCourse}
									</Button>
								{/if}
								<Button variant="outline" onclick={() => goto(resolve('/app'))}>
									<LayoutDashboardIcon />
									{labels.goToDashboard}
								</Button>
							{:else}
								<Button onclick={() => goto(resolve('/login'))}>
									<LogInIcon />
									{labels.logIn}
								</Button>
							{/if}
							{#if kind === 'serverError'}
								<Button variant="outline" onclick={reload}>
									<RotateCwIcon />
									{labels.retry}
								</Button>
							{/if}
							<Button variant="ghost" onclick={() => goto(resolve('/'))}>
								<HouseIcon />
								{labels.goHome}
							</Button>
						</div>
					</div>
				</div>
			</Sidebar.Inset>
		</div>
	</Sidebar.Provider>
</div>
