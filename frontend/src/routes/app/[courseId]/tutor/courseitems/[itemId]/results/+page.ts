import type {
	CourseAttendanceListResponse,
	CourseItemListResultsResponse,
} from '$lib/api_types.js';
import { API } from '$lib/services/api.svelte.js';

export async function load({ fetch, params }) {
	const data = API.request<null, CourseItemListResultsResponse>(
		`/api/v2/courses/${params.courseId}/items/${params.itemId}/results`,
		{},
		fetch,
	);

	const attendance = API.request<null, CourseAttendanceListResponse>(
		`/api/v2/courses/${params.courseId}/attendance`,
		{},
		fetch,
	);

	return {
		results: data,
		attendance,
	};
}
