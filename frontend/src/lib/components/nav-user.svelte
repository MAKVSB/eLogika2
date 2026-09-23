<script lang="ts">
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import SettingsIcon from '@lucide/svelte/icons/settings';

	import * as Avatar from '$lib/components/ui/avatar/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import type { LoggedUserDTO } from '$lib/api_types';
	import { API } from '$lib/services/api.svelte';

	import { m } from '$lib/paraglide/messages';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { displayUserName } from '$lib/utils';
	import { getMessaging, onMessage } from 'firebase/messaging';
	import { onMount } from 'svelte';

	let {
		user = $bindable(undefined),
	}: {
		user: LoggedUserDTO | undefined;
	} = $props();

	const sidebar = Sidebar.useSidebar();

	onMount(() => {
		const messaging = getMessaging();

		onMessage(messaging, (payload) => {
			console.log('Foreground message received', payload);

			const title = payload.notification?.title || payload.data?.title || 'New Message';

			const notificationOptions = {
				body: payload.notification?.body || payload.data?.body,
				icon: '/icons/icon-192x192.png',
				actions: [
					{ action: 'view', title: 'View Now' },
					{ action: 'close', title: 'Dismiss' },
				],
				data: {
					url: payload.data?.click_action || payload.data?.url || '/',
				},
			};

			// Show notification via service worker
			navigator.serviceWorker.ready.then((registration) => {
				registration.showNotification(title, notificationOptions);
			});
		});
	});
</script>

{#if user}
	<Sidebar.Menu>
		<Sidebar.MenuItem>
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Sidebar.MenuButton
							size="lg"
							class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
							{...props}
						>
							<Avatar.Root class="size-8 rounded-lg">
								<Avatar.Fallback class="rounded-lg">
									{user.firstName.charAt(0)}{user.familyName.charAt(0)}
								</Avatar.Fallback>
							</Avatar.Root>
							<div class="grid flex-1 text-left text-sm leading-tight">
								<span class="truncate font-medium">
									{displayUserName(user)}
								</span>
								<span class="truncate text-xs">{user.email}</span>
							</div>
							<ChevronsUpDownIcon class="ml-auto size-4" />
						</Sidebar.MenuButton>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content
					class="w-(--bits-dropdown-menu-anchor-width) min-w-56 rounded-lg"
					side={sidebar.isMobile ? 'bottom' : 'right'}
					align="end"
					sideOffset={4}
				>
					<DropdownMenu.Label class="p-0 font-normal">
						<div class="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
							<Avatar.Root class="size-8 rounded-lg">
								<Avatar.Fallback class="rounded-lg">
									{user.firstName.charAt(0)}{user.familyName.charAt(0)}
								</Avatar.Fallback>
							</Avatar.Root>
							<div class="grid flex-1 text-left text-sm leading-tight">
								<span class="truncate font-medium">
									{displayUserName(user)}
								</span>
								<span class="truncate text-xs">{user.email}</span>
							</div>
						</div>
					</DropdownMenu.Label>
					<DropdownMenu.Separator />
					<DropdownMenu.Item onclick={() => goto(resolve('/app/user'))}>
						<SettingsIcon />
						{m.profile()}
					</DropdownMenu.Item>
					<DropdownMenu.Item
						onclick={() => {
							API.refreshAccessToken();
							invalidateAll();
						}}
					>
						<SettingsIcon />
						{m.refresh_user_data()}
					</DropdownMenu.Item>
					<DropdownMenu.Item onclick={() => API.logout(false)}>
						<LogOutIcon />
						{m.logout()}
					</DropdownMenu.Item>
					<DropdownMenu.Item onclick={() => API.logout(true)}>
						<LogOutIcon />
						{m.logout_all()}
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</Sidebar.MenuItem>
	</Sidebar.Menu>
{/if}
