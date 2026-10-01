import { describe, expect, it } from 'vitest';
import {
	getErrorCopy,
	getErrorKind,
	getErrorLabels,
	toErrorLocale,
	type ErrorKind,
} from './error-pages';

const KINDS: ErrorKind[] = ['unauthorized', 'forbidden', 'notFound', 'serverError', 'generic'];
const LOCALES = ['en', 'cs'] as const;

describe('getErrorKind', () => {
	it('maps the statuses we have a dedicated page for', () => {
		expect(getErrorKind(401)).toBe('unauthorized');
		expect(getErrorKind(403)).toBe('forbidden');
		expect(getErrorKind(404)).toBe('notFound');
		expect(getErrorKind(500)).toBe('serverError');
		expect(getErrorKind(503)).toBe('serverError');
	});

	it('falls back to the generic page for anything else', () => {
		expect(getErrorKind(400)).toBe('generic');
		expect(getErrorKind(402)).toBe('generic');
		expect(getErrorKind(418)).toBe('generic');
	});
});

describe('toErrorLocale', () => {
	it('keeps known locales and falls back to english', () => {
		expect(toErrorLocale('cs')).toBe('cs');
		expect(toErrorLocale('en')).toBe('en');
		expect(toErrorLocale('de')).toBe('en');
		expect(toErrorLocale(undefined)).toBe('en');
		expect(toErrorLocale(null)).toBe('en');
	});
});

describe('error content', () => {
	it.each(KINDS)('has complete copy for %s in every locale', (kind) => {
		for (const locale of LOCALES) {
			const copy = getErrorCopy(kind, locale);

			expect(copy.title.trim().length).toBeGreaterThan(0);
			expect(copy.subtitle.trim().length).toBeGreaterThan(0);
			expect(copy.nextSteps.length).toBeGreaterThanOrEqual(2);
			expect(copy.nextSteps.every((step) => step.trim().length > 0)).toBe(true);
			expect(new Set(copy.nextSteps).size).toBe(copy.nextSteps.length);
		}
	});

	it('gives every kind a distinct title', () => {
		for (const locale of LOCALES) {
			const titles = KINDS.map((kind) => getErrorCopy(kind, locale).title);
			expect(new Set(titles).size).toBe(KINDS.length);
		}
	});

	it('translates the copy instead of repeating english', () => {
		expect(getErrorCopy('notFound', 'cs').title).not.toBe(getErrorCopy('notFound', 'en').title);
	});

	it('keeps diacritics in the czech copy', () => {
		const czech = KINDS.map((kind) => getErrorCopy(kind, 'cs'));
		const hasDiacritics = czech.some((copy) => /[áčďéěíňóřšťúůýžÁČĎÉĚÍŇÓŘŠŤÚŮÝŽ]/.test(copy.title));
		expect(hasDiacritics).toBe(true);
	});
});

describe('getErrorLabels', () => {
	it('returns labels for both locales and falls back to english', () => {
		expect(getErrorLabels('cs').nextStepsLabel).toBe('Co dál');
		expect(getErrorLabels('en').nextStepsLabel).toBe('What to do next');
		expect(getErrorLabels('xx').nextStepsLabel).toBe('What to do next');
	});
});
