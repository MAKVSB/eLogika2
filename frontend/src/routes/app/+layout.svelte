<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import AppHeader from '$lib/components/app-header.svelte';
	import AppSidebar from '$lib/components/app-sidebar.svelte';
	import { getTopMaintenances } from '$lib/maintenance.svelte';
	import { getLocale } from '$lib/paraglide/runtime';
	import { m } from '$lib/paraglide/messages';
	import { formatDateTime } from '$lib/utils';

	let { children } = $props();
	let language = getLocale();
</script>

<div class="[--header-height:calc(--spacing(14))]">
	<Sidebar.Provider class="flex flex-col">
		<AppHeader />
		<div class="flex flex-1">
			<AppSidebar />
			<Sidebar.Inset>
				<div class="mx-auto flex w-full flex-1 flex-col contain-inline-size">
					<div class="flex flex-col gap-4 bg-red-500 text-white">
						{#await getTopMaintenances() then maintenanceRecords}
							{#each maintenanceRecords as maintenanceRecord (maintenanceRecord.description_cs)}
								<p class="m-1">
									{#if new Date(maintenanceRecord.schedule.showStart).getTime() < new Date().getTime() && new Date(maintenanceRecord.schedule.end).getTime() > new Date().getTime()}
										<b>{m.date_range_from()}</b>
										{formatDateTime(maintenanceRecord.schedule.start, language, {
											dateStyle: 'medium',
											timeStyle: 'short',
										})}
										<b>{m.date_range_to()}</b>
										{formatDateTime(maintenanceRecord.schedule.end, language, {
											dateStyle: 'medium',
											timeStyle: 'short',
										})} ->
										<b>
											{#if language == 'en'}
												{maintenanceRecord.title_en}
											{:else}
												{maintenanceRecord.title_cs}
											{/if}
										</b>
										:
										{#if language == 'en'}
											{maintenanceRecord.description_en}
										{:else}
											{maintenanceRecord.description_cs}
										{/if}
									{/if}
								</p>
							{/each}
						{/await}
					</div>
					<div class="m-8">
						{@render children()}
					</div>
				</div>
			</Sidebar.Inset>
		</div>
	</Sidebar.Provider>
</div>
