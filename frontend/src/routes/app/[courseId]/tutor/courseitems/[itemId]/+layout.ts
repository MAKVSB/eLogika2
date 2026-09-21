import type { CourseItemGetByIdResponse, CourseItemListResponse } from '$lib/api_types.js';
import { API } from '$lib/services/api.svelte.js';

export async function load({ fetch, params }) {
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

	if (params.itemId === '0') {
		return {
			creating: true,
			courseItems: courseItems,
		};
	}

	const data = API.request<null, CourseItemGetByIdResponse>(
		`/api/v2/courses/${params.courseId}/items/${params.itemId}`,
		{},
		fetch,
	);

	return {
		creating: false,
		courseItem: data,
		courseItems: courseItems,
	};
}
