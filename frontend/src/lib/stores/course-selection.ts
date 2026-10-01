import { CourseUserRoleEnum, type LoggedUserCourseDTO2 } from '$lib/api_types';

/** Lightweight, serializable snapshot of a course that is worth remembering between page loads. */
export interface RememberedCourse {
	id: number;
	name: string;
	shortName: string;
	year: number;
}

/** Persisted "where was the user last" memory (last course + academic year). */
export interface CourseSelection {
	/** Owner of the memory, so another user logging in on the same browser is not affected. */
	userId: number | null;
	course: RememberedCourse | null;
	year: number;
}

/** Academic year starts in September, so 2024/2025 is represented by 2024. */
export function currentAcademicYear(date: Date = new Date()): number {
	return date.getMonth() >= 8 ? date.getFullYear() : date.getFullYear() - 1;
}

export function toRememberedCourse(course: LoggedUserCourseDTO2): RememberedCourse {
	return {
		id: course.id,
		name: course.name,
		shortName: course.shortName,
		year: course.year,
	};
}

/** Finds the course that corresponds to last active. */
export function findCourseByReference(
	courses: LoggedUserCourseDTO2[],
	reference: { id: number; name: string; shortName: string } | null | undefined,
): LoggedUserCourseDTO2 | undefined {
	if (!reference) return undefined;
	return (
		courses.find((course) => course.id === reference.id) ??
		courses.find((course) => course.name === reference.name) ??
		courses.find((course) => !!reference.shortName && course.shortName === reference.shortName)
	);
}

/** Picks the course the user should start in. */
export function resolveInitialSelection(
	courses: LoggedUserCourseDTO2[],
	remembered: CourseSelection | null | undefined,
	currentUserId: number | null,
	date: Date = new Date(),
): CourseSelection {
	const rememberedIsValid = remembered != null && remembered.userId === currentUserId;

	if (rememberedIsValid && remembered.course) {
		const matched = findCourseByReference(courses, remembered.course);
		if (matched) {
			return { userId: currentUserId, course: toRememberedCourse(matched), year: matched.year };
		}
	}

	if (rememberedIsValid) {
		const inRememberedYear = courses.find((course) => course.year === remembered.year);
		if (inRememberedYear) {
			return {
				userId: currentUserId,
				course: toRememberedCourse(inRememberedYear),
				year: inRememberedYear.year,
			};
		}
	}

	const year = currentAcademicYear(date);
	const inCurrentYear = courses.find((course) => course.year === year);
	if (inCurrentYear) {
		return {
			userId: currentUserId,
			course: toRememberedCourse(inCurrentYear),
			year: inCurrentYear.year,
		};
	}

	const first = courses[0];
	if (first) {
		return { userId: currentUserId, course: toRememberedCourse(first), year: first.year };
	}

	return { userId: currentUserId, course: null, year };
}

/** Returns the course the user should land on after switching year. */
export function selectCourseForYear(
	courses: LoggedUserCourseDTO2[],
	year: number,
	current: LoggedUserCourseDTO2 | null | undefined,
): LoggedUserCourseDTO2 | null {
	const coursesInYear = courses.filter((course) => course.year === year);
	if (coursesInYear.length === 0) return null;
	if (!current) return coursesInYear[0];

	return (
		coursesInYear.find((course) => course.name === current.name) ??
		coursesInYear.find((course) => !!current.shortName && course.shortName === current.shortName) ??
		coursesInYear[0]
	);
}

/** Permission ranking of the course roles - higher means more permissions. */
export const ROLE_PERMISSION_RANK: Record<CourseUserRoleEnum, number> = {
	[CourseUserRoleEnum.STUDENT]: 0,
	[CourseUserRoleEnum.TUTOR]: 1,
	[CourseUserRoleEnum.GARANT]: 2,
	[CourseUserRoleEnum.ADMIN]: 3,
};

/** Picks the role the user should get in a course, keeping the previous role when possible. */
export function matchRole(
	availableRoles: CourseUserRoleEnum[],
	wanted: CourseUserRoleEnum | null | undefined,
): CourseUserRoleEnum | undefined {
	if (availableRoles.length === 0) return undefined;
	if (!wanted) return availableRoles[0];
	if (availableRoles.includes(wanted)) return wanted;

	const wantedRank = ROLE_PERMISSION_RANK[wanted];

	const lower = availableRoles
		.filter((role) => ROLE_PERMISSION_RANK[role] < wantedRank)
		.sort((a, b) => ROLE_PERMISSION_RANK[b] - ROLE_PERMISSION_RANK[a])[0];
	if (lower) return lower;

	const higher = availableRoles
		.filter((role) => ROLE_PERMISSION_RANK[role] > wantedRank)
		.sort((a, b) => ROLE_PERMISSION_RANK[a] - ROLE_PERMISSION_RANK[b])[0];
	if (higher) return higher;

	return availableRoles[0];
}
