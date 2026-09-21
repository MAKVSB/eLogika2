import type {
	AutoBonusAssignmentListsResponse,
	AutoBonusGetCourseItemsResponse,
	CourseItemListResponse,
} from '$lib/api_types.js';
import { API } from '$lib/services/api.svelte.js';

export async function load({ fetch, params }) {
	const data = API.request<null, AutoBonusAssignmentListsResponse>(
		`/api/v2/courses/${params.courseId}/autobonus`,
		{},
		fetch,
	);

	const courseItems = API.request<null, CourseItemListResponse>(
		`/api/v2/courses/${params.courseId}/items`,
		{
			searchParams: {
				recursive: 'true',
				parentId: 'NULL',
			},
		},
		fetch,
	);

	const settings = API.request<null, AutoBonusGetCourseItemsResponse>(
		`/api/v2/courses/${params.courseId}/autobonus/settings`,
		{},
		fetch,
	);

	return {
		bonusPoints: data,
		courseItems,
		settings,
	};
}
