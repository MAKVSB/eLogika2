import posthog from 'posthog-js';
import type { HandleClientError } from '@sveltejs/kit';

export const handleError: HandleClientError = async ({ error, event, status, message }) => {
	const errorId = crypto.randomUUID();

	if (status !== 404) {
		posthog.captureException(error, {
			errorId,
		});
	}

	return {
		message: 'Whoops!',
		errorId,
	};
};
