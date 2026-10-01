import { describe, expect, it } from 'vitest';
import { CourseUserRoleEnum, type LoggedUserCourseDTO2 } from '$lib/api_types';
import {
	ROLE_PERMISSION_RANK,
	currentAcademicYear,
	findCourseByReference,
	matchRole,
	resolveInitialSelection,
	selectCourseForYear,
	toRememberedCourse,
	type CourseSelection,
} from './course-selection';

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

describe('currentAcademicYear', () => {
	it('uses the year before September as the start of the academic year', () => {
		expect(currentAcademicYear(new Date(2024, 7, 31))).toBe(2023); // August
		expect(currentAcademicYear(new Date(2024, 8, 1))).toBe(2024); // September
		expect(currentAcademicYear(new Date(2025, 0, 15))).toBe(2024); // January
	});
});

describe('findCourseByReference', () => {
	const courses = [
		course({ id: 1, name: 'Maths', shortName: 'MAT' }),
		course({ id: 2, name: 'Physics', shortName: 'PHY' }),
	];

	it('prefers an exact id match', () => {
		expect(findCourseByReference(courses, { id: 2, name: 'Nope', shortName: 'NOPE' })?.id).toBe(2);
	});

	it('falls back to the full name and then the shortcut', () => {
		expect(findCourseByReference(courses, { id: 99, name: 'Physics', shortName: 'X' })?.id).toBe(2);
		expect(findCourseByReference(courses, { id: 99, name: 'X', shortName: 'MAT' })?.id).toBe(1);
	});

	it('returns undefined when nothing matches', () => {
		expect(findCourseByReference(courses, { id: 99, name: 'X', shortName: 'Y' })).toBeUndefined();
	});
});

describe('resolveInitialSelection', () => {
	const userId = 42;
	const currentYear = 2024;
	const date = new Date(currentYear, 9, 1);
	const courses = [
		course({ id: 1, name: 'Older', year: 2022 }),
		course({ id: 2, name: 'Current A', year: 2024 }),
		course({ id: 3, name: 'Current B', year: 2024 }),
	];

	it('uses the remembered course when it still exists', () => {
		const remembered: CourseSelection = {
			userId,
			course: toRememberedCourse(courses[2]),
			year: currentYear,
		};
		expect(resolveInitialSelection(courses, remembered, userId, date).course?.id).toBe(3);
	});

	it('matches a remembered course by name when the id changed', () => {
		const remembered: CourseSelection = {
			userId,
			course: { id: 999, name: 'Current B', shortName: '', year: 2024 },
			year: currentYear,
		};
		expect(resolveInitialSelection(courses, remembered, userId, date).course?.id).toBe(3);
	});

	it('falls back to the first course of the remembered year', () => {
		const remembered: CourseSelection = { userId, course: null, year: 2022 };
		expect(resolveInitialSelection(courses, remembered, userId, date).course?.id).toBe(1);
	});

	it('uses the first course of the current academic year when there is no memory', () => {
		expect(resolveInitialSelection(courses, null, userId, date).course?.id).toBe(2);
	});

	it('ignores a memory that belongs to another user', () => {
		const remembered: CourseSelection = {
			userId: userId + 1,
			course: toRememberedCourse(courses[0]),
			year: 2022,
		};
		expect(resolveInitialSelection(courses, remembered, userId, date).course?.id).toBe(2);
	});

	it('falls back to the current academic year when the remembered data is invalid', () => {
		const remembered: CourseSelection = {
			userId,
			course: { id: 999, name: 'Gone', shortName: 'GONE', year: 1999 },
			year: 1999,
		};
		expect(resolveInitialSelection(courses, remembered, userId, date).course?.id).toBe(2);
	});

	it('falls back to the very first course when the current year has none', () => {
		const other = [course({ id: 5, name: 'Only', year: 2021 })];
		expect(resolveInitialSelection(other, null, userId, date).course?.id).toBe(5);
	});

	it('returns an empty selection for an empty course list', () => {
		expect(resolveInitialSelection([], null, userId, date)).toEqual({
			userId,
			course: null,
			year: currentYear,
		});
	});
});

describe('selectCourseForYear', () => {
	const current = course({ id: 2, name: 'Algorithms', shortName: 'ALG', year: 2024 });
	const courses = [
		course({ id: 10, name: 'Databases', shortName: 'DBS', year: 2023 }),
		course({ id: 11, name: 'Networks', shortName: 'NET', year: 2023 }),
		course({ id: 12, name: 'Algorithms', shortName: 'ALGX', year: 2023 }),
	];

	it('prefers a course with the same full name', () => {
		expect(selectCourseForYear(courses, 2023, current)?.id).toBe(12);
	});

	it('falls back to the shortcut when the full name does not match', () => {
		const renamed = course({ id: 3, name: 'Algorithms 2', shortName: 'ALG', year: 2024 });
		const target = [course({ id: 20, name: 'Something', shortName: 'ALG', year: 2023 })];
		expect(selectCourseForYear(target, 2023, renamed)?.id).toBe(20);
	});

	it('falls back to the first course of the selected year', () => {
		const unrelated = course({ id: 4, name: 'Other', shortName: 'OTH', year: 2024 });
		expect(selectCourseForYear(courses, 2023, unrelated)?.id).toBe(10);
	});

	it('returns null when the selected year has no courses', () => {
		expect(selectCourseForYear(courses, 1990, current)).toBeNull();
	});
});

describe('matchRole', () => {
	const { STUDENT, TUTOR, GARANT, ADMIN } = CourseUserRoleEnum;

	it('orders roles from the lowest to the highest permissions', () => {
		expect(ROLE_PERMISSION_RANK[STUDENT]).toBeLessThan(ROLE_PERMISSION_RANK[TUTOR]);
		expect(ROLE_PERMISSION_RANK[TUTOR]).toBeLessThan(ROLE_PERMISSION_RANK[GARANT]);
		expect(ROLE_PERMISSION_RANK[GARANT]).toBeLessThan(ROLE_PERMISSION_RANK[ADMIN]);
	});

	it('keeps the wanted role when the course offers it', () => {
		expect(matchRole([STUDENT, TUTOR, GARANT], TUTOR)).toBe(TUTOR);
	});

	it('falls back to the closest role with lower permissions', () => {
		expect(matchRole([STUDENT, TUTOR], GARANT)).toBe(TUTOR);
	});

	it('prefers lower permissions over higher ones', () => {
		// GARANT is unavailable: STUDENT is lower, ADMIN is higher -> STUDENT wins.
		expect(matchRole([STUDENT, ADMIN], GARANT)).toBe(STUDENT);
	});

	it('falls back to the closest role with higher permissions when none is lower', () => {
		expect(matchRole([GARANT, ADMIN], TUTOR)).toBe(GARANT);
	});

	it('uses the first role when there is no wanted role', () => {
		expect(matchRole([TUTOR, STUDENT], null)).toBe(TUTOR);
	});

	it('returns undefined for a course without roles', () => {
		expect(matchRole([], TUTOR)).toBeUndefined();
	});
});
