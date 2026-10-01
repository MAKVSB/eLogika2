import { authStore } from '$lib/stores';
import { redirectAfterLogin } from '$lib/utils';

export function load() {
	if (authStore.loggedUser !== null && authStore.loggedUser !== undefined) {
		redirectAfterLogin();
	}
}
