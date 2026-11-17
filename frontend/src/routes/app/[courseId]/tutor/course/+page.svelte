<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import {
		type CourseInsertRequest,
		type CourseInsertResponse,
		SemesterEnum,
		StudyFormEnum,
		AttendanceRequirementUnitEnum,
		type CourseDTO,
		type CourseUpdateRequest,
		type CourseUpdateResponse,
		type CourseGetByIdResponse,
		CourseUserRoleEnum,
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { TipTapDefaultContent } from '$lib/constants';
	import { enumToOptions } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';
	import { CourseUpdateRequestSchema } from '$lib/schemas';
	import type { ErrorObject } from '$lib/components/ui/form';
	import { courseStore } from '$lib/stores';
	import { resolve } from '$app/paths';
	import DateField from '$lib/components/ui/date-field/date-field.svelte';
	import { Label } from '$lib/components/ui/label';
	import { parseDate, type CalendarDate } from '@internationalized/date';
	import { getLocale } from '$lib/paraglide/runtime';

	const locale = getLocale();

	let { data, params } = $props();

	$effect(() => {
		if (data.course) {
			data.course.then((data) => setResult(data)).catch(() => {});
		} else {
			form.fields = defaultFormData;
			importDateField = undefined;
		}
	});

	// Helper state for the date-field based import date (an ISO date string lives in the form).
	let importDateField: CalendarDate | undefined = $state(undefined);

	function parseImportDate(date?: string): CalendarDate | undefined {
		if (!date) {
			return undefined;
		}
		try {
			return parseDate(date.slice(0, 10));
		} catch {
			return undefined;
		}
	}

	function handleImportDateChange() {
		form.fields.importOptions.date = importDateField ? importDateField.toString() : '';
	}

	function attendanceError(
		studyForm: 'fulltime' | 'combined',
		kind: 'lectures' | 'exercises',
		field: 'value' | 'unit',
	): string {
		const root = (form.errors.attendanceRequirements as ErrorObject) ?? {};
		const studyFormErr = (root[studyForm] as ErrorObject) ?? {};
		const kindErr = (studyFormErr[kind] as ErrorObject) ?? {};
		return (kindErr[field] as string) ?? '';
	}

	const attendanceUnitOptions = enumToOptions(
		AttendanceRequirementUnitEnum,
		m.attendance_requirement_unit_enum,
	);

	const defaultFormData: CourseDTO = {
		id: 0,
		version: 0,
		name: '',
		content: TipTapDefaultContent,
		shortname: '',
		public: false,
		year: new Date().getFullYear(),
		semester: SemesterEnum.SUMMER,
		pointsMax: 100,
		pointsMin: 51,
		importOptions: {
			date: '',
			code: '',
		},
		attendanceRequirements: {
			fulltime: {
				lectures: { value: 0, unit: AttendanceRequirementUnitEnum.PERCENT },
				exercises: { value: 0, unit: AttendanceRequirementUnitEnum.PERCENT },
			},
			combined: {
				lectures: { value: 0, unit: AttendanceRequirementUnitEnum.PERCENT },
				exercises: { value: 0, unit: AttendanceRequirementUnitEnum.PERCENT },
			},
		},
		filesToken: '',
	};
	let form = $state(Form.createForm(CourseUpdateRequestSchema, defaultFormData));

	function setResult(res: CourseGetByIdResponse | CourseInsertResponse | CourseUpdateResponse) {
		form.fields = res.data;
		importDateField = parseImportDate(res.data.importOptions.date);
		goto(resolve('/app/[courseId]/tutor/course', { courseId: params.courseId }), {
			replaceState: true,
		});
	}

	async function handleSubmit(): Promise<void> {
		let request;
		if (data.creating) {
			request = API.request<CourseInsertRequest, CourseInsertResponse>(`/api/v2/courses`, {
				method: 'POST',
				body: form.fields,
			});
		} else {
			request = API.request<CourseUpdateRequest, CourseUpdateResponse>(
				`/api/v2/courses/${params.courseId}`,
				{
					method: 'PUT',
					body: form.fields,
				},
			);
		}

		return request.then((res) => {
			setResult(res);

			// The course list is owned by the course store, so just ask it to reload.
			courseStore.loadCourses();

			if (data.creating) {
				toast.success(m.toast_success_created());
			} else {
				toast.success(m.toast_success_saved());
			}
		});
	}

	let disabled = $state(
		courseStore.activeRole != CourseUserRoleEnum.ADMIN &&
			courseStore.activeRole != CourseUserRoleEnum.GARANT,
	);
</script>

<div class="flex flex-col gap-8">
	{#await data.course}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<div class="flex flex-row justify-between">
			<h1 class="text-2xl">
				{m.management_course({ single: 'true' })}:
				<b>
					{staticResourceData?.data?.name ?? m.management_course_new()}
				</b>
			</h1>
		</div>
		<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating}>
			<div class="flex flex-col gap-4 p-2">
				<div class="grid grid-cols-1 gap-4 md:grid-cols-3">
					<Form.TextInput
						title={m.course_name()}
						name="name"
						id="name"
						type="text"
						class="col-span-2"
						bind:value={form.fields.name}
						{disabled}
						error={form.errors.name ?? ''}
					></Form.TextInput>
					<Form.TextInput
						title={m.course_shortname()}
						name="shortname"
						id="shortname"
						type="text"
						bind:value={form.fields.shortname}
						{disabled}
						error={form.errors.shortname ?? ''}
					></Form.TextInput>
				</div>
				<div class="grid grid-cols-1 gap-4 md:grid-cols-3">
					<Form.YearInput
						title={m.academic_year()}
						name="year"
						id="year"
						bind:value={form.fields.year}
						{disabled}
						error={form.errors.year ?? ''}
					></Form.YearInput>
					<Form.SingleSelect
						title={m.semester()}
						name="semester"
						id="semester"
						bind:value={form.fields.semester}
						{disabled}
						options={enumToOptions(SemesterEnum, m.semester_enum)}
						error={form.errors.semester ?? ''}
					></Form.SingleSelect>
					<Form.Checkbox
						title={m.public()}
						name="public"
						id="public"
						bind:value={form.fields.public}
						{disabled}
						error={form.errors.public ?? ''}
					></Form.Checkbox>
				</div>
				<div class="grid grid-cols-1 gap-4 md:grid-cols-3">
					<Form.TextInput
						title={m.course_points_min()}
						name="pointsMin"
						id="pointsMin"
						type="number"
						bind:value={form.fields.pointsMin}
						{disabled}
						error={form.errors.pointsMin ?? ''}
					></Form.TextInput>
					<Form.TextInput
						title={m.course_points_max()}
						name="pointsMax"
						id="pointsMax"
						type="number"
						bind:value={form.fields.pointsMax}
						{disabled}
						error={form.errors.pointsMax ?? ''}
					></Form.TextInput>
				</div>
				{#key form.fields}
					<Form.Tiptap
						title={m.course_content()}
						name="content"
						id="content"
						bind:value={form.fields.content}
						{disabled}
						error={form.errors.content}
						enableFileUpload
						enableFileLink
						courseId={params.courseId}
						filesToken={staticResourceData?.data.filesToken ?? ''}
					></Form.Tiptap>
				{/key}
				<div class="flex flex-col gap-4">
					<h3>{m.import_options()}:</h3>
					<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
						<Form.TextInput
							title={m.course_import_code()}
							name="import_code"
							id="impot_code"
							bind:value={form.fields.importOptions.code}
							{disabled}
							error={((form.errors.importOptions as ErrorObject) ?? {}).code ?? ''}
						></Form.TextInput>
						<div class="flex flex-col gap-2">
							<Label for="import_date">{m.course_import_semesterdate()}</Label>
							<DateField
								id="import_date"
								name="import_date"
								bind:value={importDateField}
								{locale}
								{disabled}
								onValueChange={handleImportDateChange}
							></DateField>
							{#if ((form.errors.importOptions as ErrorObject) ?? {}).date}
								<p class="text-sm text-red-500">
									{((form.errors.importOptions as ErrorObject) ?? {}).date}
								</p>
							{/if}
						</div>
					</div>
				</div>
				<div class="flex flex-col gap-4">
					<h3>{m.attendance_requirements_title()}:</h3>
					<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
						<div class="flex flex-col gap-4 rounded-md border p-3">
							<h4 class="font-medium">{m.study_form_enum({ value: StudyFormEnum.FULLTIME })}</h4>
							<Form.ValueUnit
								title={m.attendance_lectures()}
								name="attendance_fulltime_lectures"
								id="attendance_fulltime_lectures"
								bind:value={form.fields.attendanceRequirements.fulltime.lectures.value}
								bind:unit={form.fields.attendanceRequirements.fulltime.lectures.unit}
								unitOptions={attendanceUnitOptions}
								defaultUnit={AttendanceRequirementUnitEnum.PERCENT}
								{disabled}
								error={attendanceError('fulltime', 'lectures', 'value')}
							></Form.ValueUnit>
							<Form.ValueUnit
								title={m.attendance_exercises()}
								name="attendance_fulltime_exercises"
								id="attendance_fulltime_exercises"
								bind:value={form.fields.attendanceRequirements.fulltime.exercises.value}
								bind:unit={form.fields.attendanceRequirements.fulltime.exercises.unit}
								unitOptions={attendanceUnitOptions}
								defaultUnit={AttendanceRequirementUnitEnum.PERCENT}
								{disabled}
								error={attendanceError('fulltime', 'exercises', 'value')}
							></Form.ValueUnit>
						</div>
						<div class="flex flex-col gap-4 rounded-md border p-3">
							<h4 class="font-medium">{m.study_form_enum({ value: StudyFormEnum.COMBINED })}</h4>
							<Form.ValueUnit
								title={m.attendance_lectures()}
								name="attendance_combined_lectures"
								id="attendance_combined_lectures"
								bind:value={form.fields.attendanceRequirements.combined.lectures.value}
								bind:unit={form.fields.attendanceRequirements.combined.lectures.unit}
								unitOptions={attendanceUnitOptions}
								defaultUnit={AttendanceRequirementUnitEnum.PERCENT}
								{disabled}
								error={attendanceError('combined', 'lectures', 'value')}
							></Form.ValueUnit>
							<Form.ValueUnit
								title={m.attendance_exercises()}
								name="attendance_combined_exercises"
								id="attendance_combined_exercises"
								bind:value={form.fields.attendanceRequirements.combined.exercises.value}
								bind:unit={form.fields.attendanceRequirements.combined.exercises.unit}
								unitOptions={attendanceUnitOptions}
								defaultUnit={AttendanceRequirementUnitEnum.PERCENT}
								{disabled}
								error={attendanceError('combined', 'exercises', 'value')}
							></Form.ValueUnit>
						</div>
					</div>
				</div>
			</div>
		</Form.Root>
	{/await}
</div>
