<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import {
		type CourseInsertRequest,
		type CourseInsertResponse,
		SemesterEnum,
		type CourseDTO,
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { toast } from 'svelte-sonner';
	import { TipTapDefaultContent } from '$lib/constants';
	import { enumToOptions } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';
	import { CourseInsertRequestSchema } from '$lib/schemas';
	import type { ErrorObject } from '$lib/components/ui/form';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import DateField from '$lib/components/ui/date-field/date-field.svelte';
	import { Label } from '$lib/components/ui/label';
	import type { CalendarDate } from '@internationalized/date';
	import { getLocale } from '$lib/paraglide/runtime';

	const locale = getLocale();

	// Helper state for the date-field based import date (an ISO date string lives in the form).
	let importDateField: CalendarDate | undefined = $state(undefined);

	function handleImportDateChange() {
		form.fields.importOptions.date = importDateField ? importDateField.toString() : '';
	}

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
		filesToken: '',
	};
	let form = $state(Form.createForm(CourseInsertRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<void> {
		let request = API.request<CourseInsertRequest, CourseInsertResponse>(`/api/v2/courses`, {
			method: 'POST',
			body: form.fields,
		});

		return request.then(async (res) => {
			await API.refreshAccessToken();
			toast.success(m.toast_success_created());
			goto(
				resolve(`/app/[courseId]/tutor/course`, {
					courseId: String(res.data.id),
				}),
			);
		});
	}
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">
			{m.management_course({ single: 'true' })}:
			<b> {m.management_course_new()} </b>
		</h1>
	</div>
	<Form.Root bind:form onsubmit={handleSubmit} isCreating>
		<div class="flex flex-col gap-4 p-2">
			<div class="grid grid-cols-1 gap-4 md:grid-cols-3">
				<Form.TextInput
					title={m.course_name()}
					name="name"
					id="name"
					type="text"
					class="col-span-2"
					bind:value={form.fields.name}
					error={form.errors.name ?? ''}
				></Form.TextInput>
				<Form.TextInput
					title={m.course_shortname()}
					name="shortname"
					id="shortname"
					type="text"
					bind:value={form.fields.shortname}
					error={form.errors.shortname ?? ''}
				></Form.TextInput>
			</div>
			<div class="grid grid-cols-1 gap-4 md:grid-cols-3">
				<Form.YearInput
					title={m.academic_year()}
					name="year"
					id="year"
					bind:value={form.fields.year}
					error={form.errors.year ?? ''}
				></Form.YearInput>
				<Form.SingleSelect
					title={m.semester()}
					name="semester"
					id="semester"
					bind:value={form.fields.semester}
					options={enumToOptions(SemesterEnum, m.semester_enum)}
					error={form.errors.semester ?? ''}
				></Form.SingleSelect>
				<Form.Checkbox
					title={m.public()}
					name="public"
					id="public"
					bind:value={form.fields.public}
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
					error={form.errors.pointsMin ?? ''}
				></Form.TextInput>
				<Form.TextInput
					title={m.course_points_max()}
					name="pointsMax"
					id="pointsMax"
					type="number"
					bind:value={form.fields.pointsMax}
					error={form.errors.pointsMax ?? ''}
				></Form.TextInput>
			</div>
			{#key form.fields}
				<Form.Tiptap
					title={m.course_content()}
					name="content"
					id="content"
					bind:value={form.fields.content}
					error={form.errors.content}
					enableFileUpload
					enableFileLink
					filesToken=""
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
						error={((form.errors.importOptions as ErrorObject) ?? {}).code ?? ''}
					></Form.TextInput>
					<div class="flex flex-col gap-2">
						<Label for="import_date">{m.course_import_semesterdate()}</Label>
						<DateField
							id="import_date"
							name="import_date"
							bind:value={importDateField}
							{locale}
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
		</div>
	</Form.Root>
</div>
