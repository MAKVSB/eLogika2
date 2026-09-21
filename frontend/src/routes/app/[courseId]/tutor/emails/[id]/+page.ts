import type { EmailGetByIdResponse } from '$lib/api_types.js';
import { API } from '$lib/services/api.svelte.js';

export async function load({ fetch, params }) {
	if (params.id === '0') {
		return {
			creating: true,
		};
	}

	const data = API.request<null, EmailGetByIdResponse>(
		`/api/v2/emails/${params.courseId}/${params.id}`,
		{},
		fetch,
	);

	return {
		creating: false,
		template: data,
	};
}
