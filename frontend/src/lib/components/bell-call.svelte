<script lang="ts">
	import BellIcon from '@lucide/svelte/icons/bell';

	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages';
	import { getMessaging, getToken } from 'firebase/messaging';
	import { onMount } from 'svelte';
	import { API } from '$lib/services/api.svelte';
	import firebaseApp from '$lib/firebase';
	const messaging = getMessaging(firebaseApp);

	let permissionState = $state('default'); // "default", "granted", or "denied"

	onMount(() => {
		permissionState = Notification.permission;

		if (permissionState == 'granted') {
			updateTokenOnBackend()
				.then(() => {
					permissionState == 'granted';
				})
				.catch(() => {
					permissionState == 'default';
				});
		}
	});

	async function updateTokenOnBackend() {
		try {
			const registration = await navigator.serviceWorker.register('/new/firebase-messaging-sw.js');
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
					method: 'PUT',
					credentials: 'include'
				});
			}
		} catch (err) {
			console.log(err);
		}
	}

	async function handleEnableNotifications() {
		try {
			const permission = await Notification.requestPermission();

			if (permission === 'granted') {
				await updateTokenOnBackend();
				permissionState == 'granted';
			} else {
				permissionState == permission;
			}
		} catch (err) {}
	}
</script>

<Button onclick={handleEnableNotifications} variant="outline" size="icon">
	<BellIcon
		class="h-[1.2rem] w-[1.2rem] {permissionState == 'granted'
			? 'text-green-500'
			: ''} {permissionState == 'denied' ? 'text-red-500' : ''}"
	/>
	<span class="sr-only">Enable push notifications</span>
</Button>
