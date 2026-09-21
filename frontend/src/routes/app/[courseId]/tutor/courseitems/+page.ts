import type { CourseItemListResponse } from '$lib/api_types.js';
import { API } from '$lib/services/api.svelte.js';

export async function load({ fetch, params }) {
	const data = API.request<null, CourseItemListResponse>(
		`/api/v2/courses/${params.courseId}/items`,
		{
			searchParams: {
				recursive: 'true',
				parentId: 'NULL',
			},
		},
		fetch,
	);

	return {
		courseItems: data,
	};
}
