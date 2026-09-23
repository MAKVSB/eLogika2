<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import { onMount } from 'svelte';
	import GlobalState from '$lib/shared.svelte';
	import { toast } from 'svelte-sonner';
	import { IdentityProviderEnum, type AuthRequest, type AuthResponse } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { redirectAfterLogin, redirectToLogin } from '$lib/utils';

	let waiting = $state(true);

	onMount(async () => {
		try {
			const params = new URLSearchParams(window.location.search);
			const provider = params.get('provider') ?? undefined;
			const ticket = params.get('ticket') ?? undefined;

			if (provider == 'VSBCAS' && ticket != '') {
				const res = await API.request<AuthRequest, AuthResponse>(`/api/v2/auth/login`, {
					method: 'POST',
					body: {
						provider: IdentityProviderEnum.VSB,
						token: ticket,
					},
					credentials: 'include',
				});
				if (res.accessToken) {
					GlobalState.accessToken = res.accessToken;
					toast.success(m.toast_success_login());
					redirectAfterLogin();
				} else {
					redirectToLogin();
				}
			} else {
				redirectToLogin();
			}
		} catch (e) {
			console.error(e);
			redirectToLogin();
		}
	});
</script>

{#if waiting}
	{m.login_sso_waiting()}
{:else}
	{m.login_sso_failed()}
	{m.login_sso_redirect()}
{/if}
