<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import AppHeader from '$lib/components/app-header.svelte';
	import AppSidebar from '$lib/components/app-sidebar.svelte';
	import { API } from '$lib/services/api.svelte';
	import { onMount } from 'svelte';
	import type { UserCourseListResponse } from '$lib/api_types';
	import { toast } from 'svelte-sonner';
	import GlobalState from '$lib/shared.svelte';

	let loaded = $state(false);

	const loadData = () => {
		if (GlobalState.availableCourses.length != 0) {
			loaded = true;
		}
		API.request<null, UserCourseListResponse>(`/api/v2/courses/user`, {})
			.then((res) => {
				GlobalState.availableCourses = res.items;
				loaded = true;
			})
			.catch((err) => {
				toast.error('Failed to load available courses');
			});
	};

	onMount(() => {
		loadData();
	});

	let { children } = $props();
</script>

{#if loaded}
	{#key GlobalState.reloadCounter}
		<div class="[--header-height:calc(--spacing(14))]">
			<Sidebar.Provider class="flex flex-col">
				<AppHeader />
				<div class="flex flex-1">
					<AppSidebar />
					<Sidebar.Inset>
						<div class="mx-auto flex w-full flex-1 flex-col contain-inline-size">
							<div class="m-8">
								{@render children()}
							</div>
						</div>
					</Sidebar.Inset>
				</div>
			</Sidebar.Provider>
		</div>
	{/key}
{/if}
