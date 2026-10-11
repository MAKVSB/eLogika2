import type { AuthRequest, LogoutResponse, PushTokenDeleteRequest } from '$lib/api_types';
import { authStore, courseStore } from '$lib/stores';
import { getMessaging, unregister, onUnregistered } from 'firebase/messaging';
import { toast } from 'svelte-sonner';
import { firebaseApp } from '$lib/firebase';
import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { SvelteURL } from 'svelte/reactivity';

type HttpMethod = 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH';

interface RequestOptions<T> {
	method?: HttpMethod;
	headers?: Record<string, string>;
	body?: T;
	retry?: boolean;
	credentials?: RequestCredentials;
	searchParams?: Record<string, string>;
	keepalive?: boolean;
}

export class ApiError extends Error {
	public data: unknown;

	constructor(message: string, data: unknown) {
		super(message);
		this.data = data;
	}
}

class Api {
	constructor() {}

	baseUrl = import.meta.env.VITE_API_URL;

	public async login(formData: AuthRequest, fetchFunc?: typeof fetch): Promise<boolean> {
		let f = fetch;
		if (fetchFunc) {
			f = fetchFunc;
		}

		try {
			const res = await f(this.baseUrl + '/api/v2/auth/login', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'X-URL': window.location.href,
				},
				body: JSON.stringify(formData),
				credentials: 'include',
			});
			if (!res.ok) throw new Error('Failed to login');
			const data = await res.json();
			authStore.accessToken = data.accessToken;

			return true;
		} catch (err) {
			console.error(err);
			authStore.accessToken = null;
			return false;
		}
	}

	public async logout(all: boolean = false) {
		let url = '/api/v2/auth/logout';
		if (all) {
			url += '/all';
		}

		try {
			// Optionally also delete token
			const hasNativeSupport =
				typeof window !== 'undefined' &&
				'Notification' in window &&
				'serviceWorker' in navigator &&
				'PushManager' in window;

			if (hasNativeSupport && Notification.permission == 'granted') {
				// Unregister worker
				const registration = await navigator.serviceWorker.getRegistration(
					'/new/firebase-messaging-sw.js',
				);
				if (registration) {
					await registration.unregister();
				}

				const messaging = getMessaging(firebaseApp);
				onUnregistered(messaging, async (token) => {
					await this.request<PushTokenDeleteRequest, null>('/api/v2/auth/pushtoken', {
						body: {
							token: token,
						},
						method: 'DELETE',
						credentials: 'include',
					});
				});
				unregister(messaging);
			}
		} catch (err) {
			console.error(err);
		}

		await API.request<null, LogoutResponse>(url, {
			method: 'POST',
			credentials: 'include',
		});
		authStore.accessToken = null;
		goto(resolve('/'));
	}

	activeRefresh = $state<Promise<boolean> | null>();
	public async refreshAccessToken(fetchFunc?: typeof fetch): Promise<boolean> {
		if (this.activeRefresh) {
			return await this.activeRefresh;
		} else {
			const newRequest = this.refreshAccessTokenDebounced(fetchFunc);
			this.activeRefresh = newRequest;
			await newRequest;
			this.activeRefresh = null;
			return newRequest;
		}
	}

	private async refreshAccessTokenDebounced(fetchFunc?: typeof fetch): Promise<boolean> {
		let f = fetch;
		if (fetchFunc) {
			f = fetchFunc;
		}
		try {
			const res = await f(this.baseUrl + '/api/v2/auth/refresh', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'X-URL': window.location.href,
					...(authStore.accessToken ? { Authorization: `Bearer ${authStore.accessToken}` } : {}),
				},
				body: JSON.stringify({}),
				credentials: 'include',
			});
			if (!res.ok) throw new Error('Failed to refresh token');
			const data = await res.json();
			authStore.accessToken = data.accessToken;
			return true;
		} catch (err) {
			console.error(err);
			authStore.accessToken = null;
			return false;
		}
	}

	public async request<T, U>(
		url: string,
		options: RequestOptions<T> = {},
		fetchFunc?: typeof fetch,
		download?: boolean,
	): Promise<U> {
		let f = fetch;
		if (fetchFunc) {
			f = fetchFunc;
		}

		if (url.startsWith('/')) {
			url = '.' + url;
		}

		const fetchUrl = new SvelteURL(url, this.baseUrl);
		fetchUrl.search = new URLSearchParams(options.searchParams).toString();

		const config: RequestInit = {
			method: options.method || 'GET',
			headers: {
				...(options.body instanceof FormData ? {} : { 'Content-Type': 'application/json' }),
				...(authStore.accessToken ? { Authorization: `Bearer ${authStore.accessToken}` } : {}),
				...(options.headers || {}),
				'X-URL': window.location.href,
				'X-AS-ROLE': (courseStore.activeRole ?? 'STUDENT') as unknown as string,
			},
			body:
				options.body instanceof FormData
					? options.body
					: options.body
						? JSON.stringify(options.body)
						: undefined,
			...(options.credentials ? { credentials: options.credentials } : {}),
			keepalive: options.keepalive,
		};

		const res = await f(fetchUrl, config);

		if (res.status === 401 && options.retry !== false) {
			const refreshed = await this.refreshAccessToken();
			if (refreshed) {
				return this.request<T, U>(url, { ...options, retry: false });
			}
			throw new Error('Unauthorized: Token refresh failed');
		}
		if (!res.ok) {
			const errResBody = await res.json();
			if ('message' in errResBody) {
				toast.error(errResBody.message, {
					description: errResBody.details,
				});
				throw new ApiError(`API error`, errResBody);
			} else {
				throw new ApiError(`API error`, errResBody);
			}
		}

		const contentType = res.headers.get('Content-Type') || '';

		if (download) {
			// Prepare blob and other objects
			const blob = await res.blob();
			const a = document.createElement('a');
			const objectUrl = URL.createObjectURL(blob);
			a.href = objectUrl;

			// Get file name
			const contentDisposition = res.headers.get('content-disposition');
			console.log(res.headers.entries().toArray());
			let fileName = 'elogika-download';
			if (contentDisposition) {
				const fileNameMatch = contentDisposition.match(/filename="?(.+?)"?$/);
				if (fileNameMatch?.[1]) {
					fileName = fileNameMatch[1];
				}
			}
			a.download = fileName;

			// Download and cleanup
			document.body.appendChild(a);
			a.click();
			URL.revokeObjectURL(objectUrl);
			a.remove();
			return blob as unknown as U;
		} else {
			if (contentType && contentType.includes('application/json')) {
				return res.json() as unknown as U;
			}

			if (
				contentType.startsWith('image/') ||
				contentType.includes('application/') ||
				contentType == 'text/csv'
			) {
				return (await res.blob()) as unknown as U;
			}
			return res.text() as unknown as U;
		}
	}

	public async sendTrackingData(path?: string) {
		try {
			await fetch(this.baseUrl + '/api/v2/track', {
				method: 'POST',
				headers: {
					'X-URL': path ?? window.location.href,
					...(authStore.accessToken ? { Authorization: `Bearer ${authStore.accessToken}` } : {}),
				},
				body: JSON.stringify({
					path: path,
					timestamp: new Date().toISOString(),
				}),
			});
		} catch (err) {
			console.error('Tracking failed', err);
		}
	}
}

export const API = new Api();

// The auth store must not import the API (that would create a cycle), so the token
// refresh callback is registered here instead.
authStore.onExpiredToken = () => API.refreshAccessToken();

export function encodeJsonToBase64Url<T>(object: T): string {
	const jsonString = JSON.stringify(object);
	const utf8Bytes = new TextEncoder().encode(jsonString);
	const base64 = btoa(String.fromCharCode(...utf8Bytes)); // Correctly encode UTF-8
	return base64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, ''); // make it URL-safe
}

export function decodeBase64UrlToJson<T>(searchParamString: string | null): T {
	if (!searchParamString) {
		return {} as T;
	}

	const urlSafe = searchParamString.replace(/-/g, '+').replace(/_/g, '/');

	let base64 = urlSafe.replace(/-/g, '+').replace(/_/g, '/');
	while (base64.length % 4 !== 0) {
		base64 += '=';
	}
	const binaryString = atob(base64);
	const utf8Bytes = Uint8Array.from(binaryString, (c) => c.charCodeAt(0));
	const jsonString = new TextDecoder().decode(utf8Bytes);

	return JSON.parse(jsonString);
}
