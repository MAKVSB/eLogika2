<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import {
		type CourseInsertResponse,
		SemesterEnum,
		type CourseDuplicateRequest
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { enumToOptions } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';
	import { CourseDuplicateRequestSchema } from '$lib/schemas';
	import type { ErrorObject } from '$lib/components/ui/form';
	import { page } from '$app/state';
	import { invalidateAll } from '$app/navigation';

	let { data } = $props();

	$effect(() => {
		if (data.course) {
			data.course
				.then((data) => {
					form.fields.year = data.data.year;
					form.fields.semester = data.data.semester;
					form.fields.importOptions = data.data.importOptions;
				})
				.catch(() => {});
		} else {
			form.fields = defaultFormData;
		}
	});

	const defaultFormData: CourseDuplicateRequest = {
		year: new Date().getFullYear(),
		semester: SemesterEnum.SUMMER,
		importOptions: {
			date: '',
			code: ''
		}
	};
	let form = $state(Form.createForm(CourseDuplicateRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<any> {
		const request = API.request<CourseDuplicateRequest, CourseInsertResponse>(
			`/api/v2/courses/${page.params.courseId}/duplicate`,
			{
				method: 'POST',
				body: form.fields
			}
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
						<Form.TextInput
							title={m.course_import_semesterdate()}
							name="import_date"
							id="import_date"
							bind:value={form.fields.importOptions.date}
							error={((form.errors.importOptions as ErrorObject) ?? {}).date ?? ''}
						></Form.TextInput>
					</div>
				</div>
			</div>
		</Form.Root>
	{/await}
</div>
