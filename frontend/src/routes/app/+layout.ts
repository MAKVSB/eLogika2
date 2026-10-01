import { authStore, courseStore } from '$lib/stores';
import { redirectToLogin } from '$lib/utils';

export async function load({ fetch }) {
	if (!authStore.loggedUser) {
		redirectToLogin();
	}

	await courseStore.loadCourses(fetch);
}
