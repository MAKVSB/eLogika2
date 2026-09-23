import type { UserCourseListResponse } from '$lib/api_types';
import { API } from '$lib/services/api.svelte';
import GlobalState from '$lib/shared.svelte';
import { redirectToLogin } from '$lib/utils';
import { toast } from 'svelte-sonner';

export async function load({ fetch }) {
	if (!GlobalState.loggedUser) {
		redirectToLogin();
	}

	await API.request<null, UserCourseListResponse>(`/api/v2/courses/user`, {}, fetch)
		.then((res) => {
			GlobalState.availableCourses = res.items;
		})
		.catch((err) => {
			console.error(err);
			toast.error('Failed to load available courses');
		});
}
