import GlobalState from '$lib/shared.svelte';
import { redirectAfterLogin } from '$lib/utils';

export function load() {
	if (GlobalState.loggedUser !== null && GlobalState.loggedUser !== undefined) {
		redirectAfterLogin();
	}
}
