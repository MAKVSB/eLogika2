<script lang="ts">
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import SettingsIcon from '@lucide/svelte/icons/settings';

	import * as Avatar from '$lib/components/ui/avatar/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import type { LoggedUserDTO, LogoutResponse } from '$lib/api_types';
	import { API } from '$lib/services/api.svelte';

	import GlobalState from '$lib/shared.svelte';
	import { m } from '$lib/paraglide/messages';
	import { goto, invalidateAll } from '$app/navigation';
	import { base } from '$app/paths';
	import { displayUserName } from '$lib/utils';
	import { getMessaging, getToken } from 'firebase/messaging';
	import firebaseApp from '$lib/firebase';

	let {
		user = $bindable(undefined)
	}: {
		user: LoggedUserDTO | undefined;
	} = $props();

	const sidebar = Sidebar.useSidebar();

	async function logout(all: boolean = false) {
		let url = '/api/v2/auth/logout';
		if (all) {
			url += '/all';
		}

		let permissionState = Notification.permission;
		if (permissionState == 'granted') {
			const messaging = getMessaging(firebaseApp);
			try {
				const registration = await navigator.serviceWorker.register(
					'/new/firebase-messaging-sw.js'
				);
				const token = await getToken(messaging, {
					vapidKey:
						'BEMkcRe4pZPY6WsyXudZY3jzBfLWlA5mn52ptUI5W3vTQKujEct5hJ6GZ-PH-kvQKd4STSZBujz0pwJPrfFgyiU',
					serviceWorkerRegistration: registration
				});

				if (token) {
					await API.request<
						{
							token: string;
						},
						null
					>('/api/v2/auth/pushtoken', {
						body: {
							token: token
						},
						method: 'DELETE',
						credentials: 'include'
					});
				}
			} catch (err) {
				console.log(err);
			}
		}

		await API.request<null, LogoutResponse>(url, {
			method: 'POST',
			credentials: 'include'
		});
		GlobalState.accessToken = null;
		GlobalState.loggedUser = null;
		console.log('Transfering 10');
		goto(base + '/');
	}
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
					<DropdownMenu.Item onclick={() => goto(base + '/app/user')}>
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
					<DropdownMenu.Item onclick={() => logout(false)}>
						<LogOutIcon />
						{m.logout()}
					</DropdownMenu.Item>
					<DropdownMenu.Item onclick={() => logout(true)}>
						<LogOutIcon />
						{m.logout_all()}
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</Sidebar.MenuItem>
	</Sidebar.Menu>
{/if}
