import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { untrack } from 'svelte';
import { toast } from 'svelte-sonner';
import {
	CourseUserRoleEnum,
	UserTypeEnum,
	type LoggedUserCourseDTO2,
	type LoggedUserDTO,
	type UserCourseListResponse,
} from '$lib/api_types';
import { localStore, sessionStore } from '$lib/localstore.svelte';
import { API } from '$lib/services/api.svelte';
import { authStore } from './auth.svelte';
import {
	currentAcademicYear,
	findCourseByReference,
	matchRole,
	resolveInitialSelection,
	selectCourseForYear,
	toRememberedCourse,
	type CourseSelection,
} from './course-selection';

/**
 * Course-only global store.
 *
 * The last course and academic year are persisted in BOTH storages:
 *  - `sessionStorage` keeps the selection of the current tab, so a plain refresh stays
 *    on the very same course,
 *  - `localStorage` keeps the selection across tabs/sessions, so a newly opened tab
 *    starts on the last course the user worked with.
 *
 * The session value always wins when present, the local value is the fallback used by
 * new tabs (or after the session was cleared).
 */
export class CourseStore {
	private _availableCourses = localStore<LoggedUserCourseDTO2[]>('available_courses', []);
	private _sessionSelection = sessionStore<CourseSelection | null>('course_selection', null);
	private _localSelection = localStore<CourseSelection | null>('course_selection', null);

	private _loggedUser = $state<LoggedUserDTO | null>(null);
	private _activeCourse = $state<LoggedUserCourseDTO2 | null>(null);
	private _activeYear = $state<number>(
		this.readRememberedSelection()?.year ?? currentAcademicYear(),
	);
	private _activeRole = localStore<CourseUserRoleEnum | undefined>('active_role', undefined);

	/** In-flight course load, so concurrent requests collapse into a single one. */
	private _activeLoad: Promise<void> | null = null;

	get availableCourses() {
		return this._availableCourses.value;
	}
	set availableCourses(val) {
		this._availableCourses.value = val;
		if (this._loggedUser) this.resolveActiveCourse();
	}

	get activeCourse() {
		return this._activeCourse;
	}
	set activeCourse(val) {
		this._activeCourse = val;
		if (val) this.applyCourse(val);
	}

	get activeYear() {
		return this._activeYear;
	}

	get activeRole() {
		if (this._activeRole.value) {
			return this._activeRole.value;
		}
		if (this._loggedUser?.type == UserTypeEnum.ADMIN) {
			return CourseUserRoleEnum.ADMIN;
		}
		return this._activeRole.value;
	}
	set activeRole(val) {
		this._activeRole.value = val;
		if (this.activeCourse) {
			goto(
				resolve('/app/[courseId]', {
					courseId: String(this.activeCourse.id),
				}),
			);
		} else {
			goto(resolve('/app/'));
		}
	}

	/** Called by the auth store whenever the logged-in user changes. */
	setUser(user: LoggedUserDTO | null) {
		this._loggedUser = user;

		if (!user) {
			this._activeCourse = null;
			this._activeRole.value = undefined;
			return;
		}

		if (this.availableCourses.length > 0) {
			this.resolveActiveCourse();
		}
	}

	/** Single point of responsibility for loading the courses of the logged-in user. */
	async loadCourses(fetchFunc?: typeof fetch): Promise<void> {
		if (!this._loggedUser) return;

		if (this._activeLoad) return this._activeLoad;

		const load = this.runLoadCourses(fetchFunc);
		this._activeLoad = load;
		try {
			await load;
		} finally {
			this._activeLoad = null;
		}
	}

	private async runLoadCourses(fetchFunc?: typeof fetch): Promise<void> {
		try {
			const res = await API.request<null, UserCourseListResponse>(
				`/api/v2/courses/user`,
				{},
				fetchFunc,
			);
			this.availableCourses = res.items;
		} catch (err) {
			console.error(err);
			toast.error('Failed to load available courses');
		}
	}

	/**
	 * Switches the selected academic year and returns the course the user should end up in
	 * (same full name, then same shortcut, then the first course of the year).
	 */
	selectYear(year: number): LoggedUserCourseDTO2 | null {
		const next = selectCourseForYear(this.availableCourses, year, this.activeCourse);
		if (next) {
			this.activeCourse = next;
			return next;
		}

		this._activeYear = year;
		this.persistSelection({ userId: this._loggedUser?.id ?? null, course: null, year });
		return null;
	}

	/**
	 * Resolves `activeCourse` from the persisted selection (session first, then local) and
	 * falls back to the first course of the current academic year.
	 */
	private resolveActiveCourse() {
		const selection = resolveInitialSelection(
			this.availableCourses,
			this.readRememberedSelection(),
			this._loggedUser?.id ?? null,
		);
		if (selection.course) {
			const matched = findCourseByReference(this.availableCourses, selection.course);
			if (matched) {
				this.activeCourse = matched;
				return;
			}
		}

		this._activeCourse = null;
		this._activeYear = selection.year;
	}

	private applyCourse(course: LoggedUserCourseDTO2) {
		this._activeYear = course.year;
		this.persistSelection({
			userId: this._loggedUser?.id ?? null,
			course: toRememberedCourse(course),
			year: course.year,
		});

		// Keep a sensible role when switching courses: the same role when the course
		// offers it, otherwise the closest role with lower permissions and finally the
		// closest role with higher permissions.
		const matchedRole = matchRole(course.roles as CourseUserRoleEnum[], this.activeRole);
		if (matchedRole) this._activeRole.value = matchedRole;
	}

	private readRememberedSelection(): CourseSelection | null {
		return this._sessionSelection.value ?? this._localSelection.value;
	}

	private persistSelection(selection: CourseSelection) {
		this._sessionSelection.value = selection;
		this._localSelection.value = selection;
	}
}

export const courseStore = new CourseStore();

// Hydrate from the persisted auth token right away, so the last course is restored (from
// the cached `available_courses`) before the first request resolves.
courseStore.setUser(authStore.loggedUser);

// Reactive glue: (re)load the available courses whenever the access token changes, i.e.
// on login, token update and token refresh. Effects run outside any component here, so a
// dedicated `$effect.root` is needed.
$effect.root(() => {
	$effect(() => {
		const token = authStore.accessToken;
		if (!token) return;

		// `loadCourses` reads and writes store state; keeping it out of the dependency
		// tracking avoids the effect re-running on its own updates.
		untrack(() => void courseStore.loadCourses());
	});
});
