import { AttendanceRequirementUnitEnum, type AttendanceRequirement } from '$lib/api_types';

export function attendancePercent(attended: number, total: number): number {
	if (total <= 0) return 0;
	return Math.round((attended / total) * 100);
}

// null = no requirement was set for this course/study form, so there is nothing to compare against.
export function attendanceMeetsRequirement(
	attended: number,
	total: number,
	required: AttendanceRequirement,
): boolean | null {
	if (required.value <= 0) return null;
	if (required.unit === AttendanceRequirementUnitEnum.COUNT) {
		return attended >= required.value;
	}
	return attendancePercent(attended, total) >= required.value;
}
