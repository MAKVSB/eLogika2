import { jwtDecode } from 'jwt-decode';
import posthog from 'posthog-js';
import { UserTypeEnum, type LoggedUserDTO } from '$lib/api_types';
import { localStore } from '$lib/localstore.svelte';

interface AccessTokenPayload {
	exp: number;
	user: LoggedUserDTO;
}

function decodeLoggedUser(token: string | null): LoggedUserDTO | null {
	if (!token) return null;

	try {
		return jwtDecode<AccessTokenPayload>(token).user ?? null;
	} catch (error) {
		console.error('Failed to decode access token', error);
		return null;
	}
}

/** Authentication-only global store. */
export class AuthStore {
	private _accessToken = localStore<string | null>('access_token', null);

	loggedUser = $derived(decodeLoggedUser(this._accessToken.value));

	get accessToken() {
		return this._accessToken.value;
	}
	set accessToken(val) {
		this._accessToken.value = val;

		if (!val) {
			posthog.identify('anonymous');
		} else {
			try {
				const userData = jwtDecode<AccessTokenPayload>(val);
				posthog.identify(userData.user.email);

				if (userData.exp < Date.now() / 1000) {
					this.onExpiredToken?.();
				}
			} catch (error) {
				console.error('Failed to decode access token', error);
			}
		}

		// `loggedUser` is derived from the token - notify subscribers synchronously so
		// the course store is updated before any navigation happens.
		this.onUserChange?.(decodeLoggedUser(val));
	}

	get isAdmin() {
		return this.loggedUser?.type === UserTypeEnum.ADMIN;
	}

	/** Called whenever the logged-in user changes (login, logout, refresh). */
	onUserChange: ((user: LoggedUserDTO | null) => void) | null = null;

	/** Called when a token is set but is already expired, so it can be refreshed. */
	onExpiredToken: (() => void) | null = null;
}

export const authStore = new AuthStore();
