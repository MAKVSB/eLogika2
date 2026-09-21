import type { TermsGetByIdResponse } from '$lib/api_types.js';
import { API } from '$lib/services/api.svelte.js';

export async function load({ fetch, params, url }) {
	const creating = params.termId == '0';
	const searchId = creating ? url.searchParams.get('duplicate') : params.termId;

	let data = undefined;
	if (searchId) {
		data = API.request<null, TermsGetByIdResponse>(
			`/api/v2/courses/${params.courseId}/items/${params.itemId}/terms/${searchId}`,
			{},
			fetch,
		);
	}

	return {
		creating,
		term: data,
	};
}
