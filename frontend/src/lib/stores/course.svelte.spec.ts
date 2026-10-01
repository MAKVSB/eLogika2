import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { UserTypeEnum, type LoggedUserCourseDTO2, type LoggedUserDTO } from '$lib/api_types';
import { API } from '$lib/services/api.svelte';

// The store pulls in navigation, toasts and the auth store; keep the test offline and
// free of side effects. The real API client is used (with its request spied on) so the
// store <-> service import graph is exercised too.
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));
vi.mock('svelte-sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));

import { CourseStore } from './course.svelte';

function course(
	overrides: Partial<LoggedUserCourseDTO2> & { id: number; name: string },
): LoggedUserCourseDTO2 {
	return {
		shortName: '',
		public: false,
		roles: [],
		year: 2024,
		semester: 'WINTER' as LoggedUserCourseDTO2['semester'],
		chapterId: 1,
		announcements: [],
		...overrides,
	};
}

function user(id = 1): LoggedUserDTO {
	return { id, type: UserTypeEnum.NORMAL } as unknown as LoggedUserDTO;
}

describe('CourseStore.loadCourses', () => {
	beforeEach(() => {
		// jsdom does not always expose the storage globals to the test scope.
		globalThis.localStorage?.clear();
		globalThis.sessionStorage?.clear();
	});

	afterEach(() => {
		vi.restoreAllMocks();
	});

	it('loads courses through the API client and stores them', async () => {
		const store = new CourseStore();
		const items = [course({ id: 1, name: 'Maths' })];
		const request = vi.spyOn(API, 'request').mockResolvedValue({ items } as never);
		store.setUser(user());

		await store.loadCourses();

		expect(request).toHaveBeenCalledWith('/api/v2/courses/user', {}, undefined);
		expect(store.availableCourses).toEqual(items);
	});

	it('collapses concurrent calls into a single request', async () => {
		const store = new CourseStore();
		let resolveRequest!: (value: unknown) => void;
		const request = vi
			.spyOn(API, 'request')
			.mockImplementation(() => new Promise((resolve) => (resolveRequest = resolve)) as never);
		store.setUser(user());

		const first = store.loadCourses();
		const second = store.loadCourses();
		resolveRequest({ items: [] });
		await Promise.all([first, second]);

		expect(request).toHaveBeenCalledTimes(1);
	});

	it('forwards the provided fetch function to the API client', async () => {
		const store = new CourseStore();
		const request = vi.spyOn(API, 'request').mockResolvedValue({ items: [] } as never);
		const fetchFunc = vi.fn();
		store.setUser(user());

		await store.loadCourses(fetchFunc as unknown as typeof fetch);

		expect(request).toHaveBeenCalledWith('/api/v2/courses/user', {}, fetchFunc);
	});

	it('does nothing when no user is logged in', async () => {
		const store = new CourseStore();
		const request = vi.spyOn(API, 'request');

		await store.loadCourses();

		expect(request).not.toHaveBeenCalled();
	});

	it('keeps the previous courses when the request fails', async () => {
		const store = new CourseStore();
		vi.spyOn(API, 'request').mockRejectedValue(new Error('boom'));
		store.setUser(user());

		const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
		await store.loadCourses();
		errorSpy.mockRestore();

		expect(store.availableCourses).toEqual([]);
	});
});
