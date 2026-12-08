import posthog, { type PostHogConfig } from 'posthog-js';

const POSTHOG_API_HOST = 'https://eu.i.posthog.com';

async function isPosthogReachable(): Promise<boolean> {
	try {
		await fetch(`${POSTHOG_API_HOST}/flags/?v=2`, {
			method: 'GET',
			mode: 'no-cors',
			cache: 'no-store',
			credentials: 'omit',
		});
		return true;
	} catch {
		return false;
	}
}

export async function initPosthog(config: Partial<PostHogConfig>): Promise<boolean> {
	if (!(await isPosthogReachable())) {
		console.info('PostHog is blocked by the browser, analytics disabled');
		return false;
	}

	posthog.init(import.meta.env.VITE_POSTHOG_KEY, {
		...config,
		api_host: POSTHOG_API_HOST,
	});
	return true;
}
