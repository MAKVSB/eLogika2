import { error } from '@sveltejs/kit';
import { authStore } from '$lib/stores';
import type { LayoutLoad } from './$types';

/**
 * Access check for a course. Users without a role in it get the global 403 error page
 * (which keeps the sidebar available) instead of being silently bounced to the dashboard.
 *
 * A logged-out visitor is not handled here: `app/+layout.ts` already redirects to login.
 */
export const load: LayoutLoad = ({ params }) => {
	const user = authStore.loggedUser;
	if (!user) return;

	const courseId = Number(params.courseId);
	if (!isNaN(courseId) && user.courses.some((course) => course.id === courseId)) return;

	error(403);
};
