/**
 * Content for the global error pages (401 / 403 / 404 / 5xx / everything else).
 *
 * The copy is multilingual (English + Czech, matching the paraglide locales) and
 * deliberately lives next to the stores instead of in the paraglide message files: it is
 * long-form, page-specific content that would be awkward as `m.some_message()` keys.
 */

export type ErrorKind = 'unauthorized' | 'forbidden' | 'notFound' | 'serverError' | 'generic';

export type ErrorLocale = 'en' | 'cs';

export interface ErrorCopy {
	title: string;
	subtitle: string;
	/** Concrete "what to do next" steps. */
	nextSteps: string[];
}

export interface ErrorLabels {
	statusLabel: string;
	nextStepsLabel: string;
	goToDashboard: string;
	goToCourse: string;
	goHome: string;
	logIn: string;
	retry: string;
}

const EN: Record<ErrorKind, ErrorCopy> = {
	unauthorized: {
		title: 'Sign in required',
		subtitle:
			'This page is only available to signed-in users, and your session is not active right now.',
		nextSteps: [
			'Sign in again — you will be returned to the page you were trying to open.',
			'If you were working a moment ago, the session simply timed out. Nothing was lost.',
		],
	},
	forbidden: {
		title: 'You do not have access to this course',
		subtitle:
			'You are signed in, but your account has no role in this course. Only its members can open it.',
		nextSteps: [
			'Open one of your own courses from the dashboard.',
			'If you believe you should have access, ask the course garant or an administrator to assign you the role.',
		],
	},
	notFound: {
		title: 'Page not found',
		subtitle:
			'This address does not match anything in the application. The page may have been renamed or removed.',
		nextSteps: [
			'Check the address for a typo.',
			'Use the sidebar or the dashboard to get back to your course.',
			'If you followed a link inside eLogika, it may be outdated — let us know and we will fix it.',
		],
	},
	serverError: {
		title: 'Something failed on our side',
		subtitle:
			'The request could not be completed because of an error on the server. Nothing was changed or saved.',
		nextSteps: [
			'Try again in a moment.',
			'If it keeps happening, contact support and mention the time it occurred.',
		],
	},
	generic: {
		title: 'The page could not be displayed',
		subtitle: 'The request was interrupted before the page could be loaded.',
		nextSteps: [
			'Try again.',
			'If the problem repeats, contact support and tell us which address you were on.',
		],
	},
};

const CS: Record<ErrorKind, ErrorCopy> = {
	unauthorized: {
		title: 'Nutné se přihlásit',
		subtitle:
			'Tahle stránka je dostupná jen přihlášeným uživatelům a momentálně nemáš aktivní relaci.',
		nextSteps: [
			'Přihlas se znovu — vrátíš se na stránku, kterou jsi otevíral/a.',
			'Pokud jsi před chvíli pracoval/a, relace jen vypršela. Nic se neztratilo.',
		],
	},
	forbidden: {
		title: 'K tomuto předmětu nemáš přístup',
		subtitle:
			'Jsi přihlášený/á, ale tvůj účet nemá v tomto předmětu žádnou roli. Otevřít ho mohou jen jeho členové.',
		nextSteps: [
			'Otevři některý ze svých předmětů na nástěnce.',
			'Myslíš-li, že přístup mít máš, popros garanta předmětu nebo administrátora, aby ti roli doplnil/a.',
		],
	},
	notFound: {
		title: 'Stránka nenalezena',
		subtitle:
			'Tato adresa na nic v aplikaci neukazuje. Stránka mohla být přejmenována nebo odstraněna.',
		nextSteps: [
			'Zkontroluj adresu, jestli v ní není překlep.',
			'Vrať se do svého předmětu přes postranní menu nebo nástěnku.',
			'Pokud jsi šel/a z odkazu v eLogice, může být zastaralý — napiš nám a opravíme ho.',
		],
	},
	serverError: {
		title: 'Chyba na naší straně',
		subtitle:
			'Požadavek se nepodařilo dokončit kvůli chybě na serveru. Nic nebylo změněno ani uloženo.',
		nextSteps: [
			'Zkuste to za chvíli znovu.',
			'Pokud to pokračuje, napiš na podporu a uveď čas, kdy to nastalo.',
		],
	},
	generic: {
		title: 'Stránku se nepodařilo zobrazit',
		subtitle: 'Požadavek byl přerušen dřív, než se stránka mohla načíst.',
		nextSteps: [
			'Zkuste to znovu.',
			'Pokud se potí opakuje, napiš na podporu a uveď adresu, na které jsi byl/a.',
		],
	},
};

const COPY: Record<ErrorLocale, Record<ErrorKind, ErrorCopy>> = { en: EN, cs: CS };

const LABELS: Record<ErrorLocale, ErrorLabels> = {
	en: {
		statusLabel: 'Error',
		nextStepsLabel: 'What to do next',
		goToDashboard: 'Go to dashboard',
		goToCourse: 'Back to my course',
		goHome: 'Go to home',
		logIn: 'Log in',
		retry: 'Try again',
	},
	cs: {
		statusLabel: 'Chyba',
		nextStepsLabel: 'Co dál',
		goToDashboard: 'Přejít na nástěnku',
		goToCourse: 'Zpět do předmětu',
		goHome: 'Přejít na úvod',
		logIn: 'Přihlásit se',
		retry: 'Zkusit znovu',
	},
};

/** Falls back to English for anything that is not a known locale. */
export function toErrorLocale(locale: string | null | undefined): ErrorLocale {
	return locale === 'cs' ? 'cs' : 'en';
}

/** Maps an HTTP status onto the flavour of the error page we render. */
export function getErrorKind(status: number): ErrorKind {
	switch (status) {
		case 401:
			return 'unauthorized';
		case 403:
			return 'forbidden';
		case 404:
			return 'notFound';
		default:
			return status >= 500 ? 'serverError' : 'generic';
	}
}

export function getErrorCopy(kind: ErrorKind, locale: string | null | undefined): ErrorCopy {
	const resolved = toErrorLocale(locale);
	return COPY[resolved][kind] ?? COPY[resolved].generic;
}

export function getErrorLabels(locale: string | null | undefined): ErrorLabels {
	return LABELS[toErrorLocale(locale)];
}
