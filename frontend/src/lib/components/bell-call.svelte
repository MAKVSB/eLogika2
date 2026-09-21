<script lang="ts">
	import BellIcon from '@lucide/svelte/icons/bell';

	import { Button } from '$lib/components/ui/button/index.js';
	import {
		getMessaging,
		register,
		onRegistered,
		onMessage,
		isSupported as checkFirebaseSupport,
	} from 'firebase/messaging';
	import { onMount } from 'svelte';
	import { API } from '$lib/services/api.svelte';
	import { firebaseApp, vapidKey } from '$lib/firebase';
	import { toast } from 'svelte-sonner';
	import Loader from './ui/loader/loader.svelte';
	import type { PushTokenPutRequest } from '$lib/api_types';

	let isSupported = $state(false);
	let isLoading = $state(false);
	let permissionState = $state<'default' | 'granted' | 'denied'>('default');

	onMount(async () => {
		const hasNativeSupport =
			typeof window !== 'undefined' &&
			'Notification' in window &&
			'serviceWorker' in navigator &&
			'PushManager' in window;

		if (!hasNativeSupport) return;

		const supported = await checkFirebaseSupport();
		if (!supported) return;

		isSupported = true;
		permissionState = Notification.permission;

		// 3. Pokud už uživatel dříve práva udělil, ověříme / obnovíme token
		if (permissionState === 'granted') {
			await syncToken();
		}
	});

	async function syncToken() {
		try {
			isLoading = true;
			const registration = await navigator.serviceWorker.register('/new/firebase-messaging-sw.js');
			await navigator.serviceWorker.ready;
			const messaging = getMessaging(firebaseApp);

			onRegistered(messaging, (installationId) => {
				console.log('Registered installation ID:', installationId);

				// Send the Firebase Installation ID to your app server and update the UI if needed.
				updateTokenOnBackend(installationId);
			});

			register(messaging, {
				vapidKey,
				serviceWorkerRegistration: registration,
			});

			// Obsluha notifikací, když má uživatel aplikaci aktivně otevřenou
			onMessage(messaging, (payload) => {
				toast.info(payload.notification?.body || '');
			});
		} catch (error) {
			console.error('Chyba při inicializaci push tokenu:', error);
		} finally {
			isLoading = false;
		}
	}

	async function updateTokenOnBackend(newToken: string) {
		try {
			if (newToken) {
				await API.request<PushTokenPutRequest, null>('/api/v2/auth/pushtoken', {
					body: {
						token: newToken,
					},
					method: 'PUT',
					credentials: 'include',
				});
			}
		} catch (err) {
			console.log(err);
		}
	}

	async function handleEnableNotifications() {
		if (isSupported) {
			try {
				const permission = await Notification.requestPermission();
				permissionState = permission;

				if (permission === 'granted') {
					await syncToken();
				}
			} catch (err) {
				console.error(err);
			}
		}
	}
</script>

{#if isSupported}
	<Button onclick={handleEnableNotifications} variant="outline" size="icon">
		{#if isLoading}
			<Loader></Loader>
		{:else}
			<BellIcon
				class="h-[1.2rem] w-[1.2rem] {permissionState == 'granted'
					? 'text-green-500'
					: ''} {permissionState == 'denied' ? 'text-red-500' : ''}"
			/>
		{/if}
		<span class="sr-only">Enable push notifications</span>
	</Button>
{/if}
