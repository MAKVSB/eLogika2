<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import {
		type CourseInsertResponse,
		SemesterEnum,
		type CourseDuplicateRequest,
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { enumToOptions } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';
	import { CourseDuplicateRequestSchema } from '$lib/schemas';
	import type { ErrorObject } from '$lib/components/ui/form';
	import { invalidateAll } from '$app/navigation';
	import DateField from '$lib/components/ui/date-field/date-field.svelte';
	import { Label } from '$lib/components/ui/label';
	import { parseDate, type CalendarDate } from '@internationalized/date';
	import { getLocale } from '$lib/paraglide/runtime';

	const locale = getLocale();

	let { data, params } = $props();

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

	$effect(() => {
		if (data.course) {
			data.course
				.then((data) => {
					form.fields.year = data.data.year;
					form.fields.semester = data.data.semester;
					form.fields.importOptions = data.data.importOptions;
					importDateField = parseImportDate(data.data.importOptions.date);
				})
				.catch(() => {});
		} else {
			form.fields = defaultFormData;
			importDateField = undefined;
		}
	});

	const defaultFormData: CourseDuplicateRequest = {
		year: new Date().getFullYear(),
		semester: SemesterEnum.SUMMER,
		importOptions: {
			date: '',
			code: '',
		},
	};
	let form = $state(Form.createForm(CourseDuplicateRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<void> {
		const request = API.request<CourseDuplicateRequest, CourseInsertResponse>(
			`/api/v2/courses/${params.courseId}/duplicate`,
			{
				method: 'POST',
				body: form.fields,
			},
		);

		return request.then(() => {
			invalidateAll();
			toast.success(m.toast_success_saved());
		});
	}
</script>

<div class="flex flex-col gap-8">
	{#await data.course}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<div class="flex flex-row justify-between">
			<h1 class="text-2xl">
				Course duplication:
				<b>
					{staticResourceData?.data?.name ?? 'New course'}
				</b>
			</h1>
		</div>
		<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating}>
			<div class="flex flex-col gap-4 p-2">
				<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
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
				</div>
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
	{/await}
</div>
