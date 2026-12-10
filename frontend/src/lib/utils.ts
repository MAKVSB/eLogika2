import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { page } from '$app/state';
import { type ClassValue, clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChild<T> = T extends { child?: any } ? Omit<T, 'child'> : T;
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChildren<T> = T extends { children?: any } ? Omit<T, 'children'> : T;
export type WithoutChildrenOrChild<T> = WithoutChildren<WithoutChild<T>>;
export type WithElementRef<T, U extends HTMLElement = HTMLElement> = T & { ref?: U | null };

export function enumToOptions<T extends Record<string, any>>(
	en: T,
	langFunc?: (inputs: any, options?: any) => string,
	langParams?: any,
) {
	return Object.values(en).map((value) => {
		return {
			value: value,
			display: langFunc ? langFunc({ value: String(value), ...langParams }) : value,
		};
	});
}

export function deepMerge(target: any, source: any) {
	for (const key in source) {
		if (source[key] && typeof source[key] === 'object' && !Array.isArray(source[key])) {
			if (!target[key]) target[key] = {};
			deepMerge(target[key], source[key]);
		} else if (Array.isArray(source[key]) && Array.isArray(target[key])) {
			target[key] = [...target[key], ...source[key]];
		} else {
			target[key] = source[key];
		}
	}
	return target;
}

export function displayUserName(
	pud: {
		degreeBefore: string;
		firstName: string;
		familyName: string;
		degreeAfter: string;
	},
	listing = false,
) {
	if (listing) {
		const degrees = [];
		if (pud.degreeBefore != '') {
			degrees.push(pud.degreeBefore);
		}
		if (pud.degreeAfter != '') {
			degrees.push(pud.degreeAfter);
		}

		return `${pud.familyName} ${pud.firstName} ${degrees.length != 0 ? `(${degrees.join(', ')})` : ''}`;
	}

	return `${pud.degreeBefore} ${pud.firstName} ${pud.familyName}${pud.degreeAfter && pud.degreeAfter != '' ? ', ' + pud.degreeAfter : ''}`;
}

export function intToLabel(n: number) {
	let label = '';
	while (n >= 0) {
		label = String.fromCharCode('a'.charCodeAt(0) + (n % 26)) + label;
		n = Math.floor(n / 26) - 1;
	}
	return label;
}

const redirectStorageVar = 'auth_redirect';

export function redirectToLogin() {
	console.log('redirection to login from', page);
	localStorage.setItem(redirectStorageVar, page.url.pathname + page.url.search);
	throw goto(resolve('/login'));
}

export function redirectAfterLogin() {
	const returnTo = localStorage.getItem(redirectStorageVar);
	localStorage.removeItem(redirectStorageVar);
	if (!returnTo || returnTo == '') {
		goto(resolve('/app'));
	} else {
		localStorage.removeItem(redirectStorageVar);
		goto(returnTo);
	}
}

export const byDisplay = (a, b) => {
	const textA = (a?.display ?? '').toString();
	const textB = (b?.display ?? '').toString();
	return textA.localeCompare(textB, undefined, { sensitivity: 'base' });
};

// All test deadlines/schedules are set by the school in this timezone, so we pin
// display to it rather than the viewer's device timezone - otherwise the same
// deadline shows a different wall-clock time depending on the student's device settings.
export const APP_TIMEZONE = 'Europe/Prague';

/**
 * Formats points for display, always with a decimal comma (e.g. `12,5`) regardless of the
 * UI language or the viewer's browser locale. Grouping is disabled so large values don't get
 * a locale-specific thousands separator.
 */
export function formatPoints(
	points: number | null | undefined,
	options: { minDecimals?: number; maxDecimals?: number } = {},
): string {
	if (points === null || points === undefined || Number.isNaN(points)) return '';
	const { minDecimals = 0, maxDecimals = 2 } = options;
	return new Intl.NumberFormat('cs-CZ', {
		minimumFractionDigits: minDecimals,
		maximumFractionDigits: Math.max(minDecimals, maxDecimals),
		useGrouping: false,
	}).format(points);
}

export function formatDateTime(
	dateTime: string | number | Date,
	locale: string,
	options: Intl.DateTimeFormatOptions = {},
) {
	return new Date(dateTime).toLocaleString(locale, { ...options, timeZone: APP_TIMEZONE });
}
