<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import {
		StudyFormEnum,
		type ClassDTO,
		ClassTypeEnum,
		WeekDayEnum,
		WeekParityEnum,
		type ClassInsertRequest,
		type ClassUpdateRequest,
		type ClassInsertResponse,
		type ClassUpdateResponse,
		type ClassGetByIdResponse,
		type StringDate,
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { ClassUpdateRequestSchema } from '$lib/schemas';
	import { enumToOptions } from '$lib/utils.js';
	import { m } from '$lib/paraglide/messages.js';
	import TutorView from './TutorView/TutorView.svelte';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import UserAddDialog from './UserAddDialog/UserAddDialog.svelte';
	import { buttonVariants } from '$lib/components/ui/button';
	import CustomDatesField, {
		type CustomDateRowData,
	} from './CustomDatesField/CustomDatesField.svelte';
	import { getLocalTimeZone, parseDate, today } from '@internationalized/date';
	import { getLocale } from '$lib/paraglide/runtime';

	const locale = getLocale();

	let { data, params } = $props();

	let dialogOpen = $state(false);
	$effect(() => {
		if (data.courseItem) {
			data.courseItem.then((data) => setResult(data)).catch(() => {});
		} else {
			form.fields = defaultFormData;
			setCustomDatesFromData([]);
		}
	});

	const defaultFormData: ClassDTO = {
		id: 0,
		version: 0,
		name: '',
		room: '',
		type: ClassTypeEnum.C,
		studyForm: StudyFormEnum.FULLTIME,
		timeFrom: '07:15',
		timeTo: '08:45',
		day: WeekDayEnum.MONDAY,
		weekParity: WeekParityEnum.BOTH,
		studentLimit: 0,
		customDates: [],
		tutors: [],
		importOptions: {
			code: '',
		},
	};
	let form = $state(Form.createForm(ClassUpdateRequestSchema, defaultFormData));

	// Helper state for the date-field based custom dates list (ISO date strings live in the form).
	// Each row carries a stable id so #each can key on something other than array position.
	let nextCustomDateId = 0;
	let customDateRows: CustomDateRowData[] = $state([]);

	// Keep the form's ISO date strings in sync whenever a row is added, removed or edited
	$effect(() => {
		form.fields.customDates = customDateRows.map((row) => row.value.toString());
	});

	function setCustomDatesFromData(dates?: StringDate[] | null) {
		customDateRows = (dates ?? []).map((date) => ({
			id: nextCustomDateId++,
			value: parseDate(String(date).slice(0, 10)),
		}));
	}

	function addCustomDate() {
		customDateRows.push({ id: nextCustomDateId++, value: today(getLocalTimeZone()) });
	}

	function removeCustomDate(id: number) {
		customDateRows = customDateRows.filter((row) => row.id !== id);
	}

	function setResult(res: ClassGetByIdResponse | ClassInsertResponse | ClassUpdateResponse) {
		form.fields = res.data;
		setCustomDatesFromData(res.data.customDates);
		console.log('Transfering 22');
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(String(res.data.id), {
			replaceState: true,
		});
	}

	async function handleSubmit(): Promise<void> {
		let request;
		if (data.creating) {
			request = API.request<ClassInsertRequest, ClassInsertResponse>(
				`/api/v2/courses/${params.courseId}/classes`,
				{
					method: 'POST',
					body: form.fields,
				},
			);
		} else {
			request = API.request<ClassUpdateRequest, ClassUpdateResponse>(
				`/api/v2/courses/${params.courseId}/classes/${params.classId}`,
				{
					method: 'PUT',
					body: form.fields,
				},
			);
		}
		return request.then((res) => {
			setResult(res);
			if (data.creating) {
				toast.success(m.toast_success_created());
			} else {
				toast.success(m.toast_success_saved());
			}
		});
	}
</script>

<div class="flex flex-col gap-8">
	{#await data.courseItem}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<div class="flex flex-row justify-between">
			<h1 class="mb-8 text-2xl">
				{m.management_class({ single: 'true' })}:
				<b>
					{staticResourceData?.data?.name ?? m.management_class_new()}
				</b>
			</h1>
		</div>
		<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating}>
			<div class="flex flex-col gap-4 p-2">
				<Form.TextInput
					title={m.classes_name()}
					name="name"
					id="name"
					type="text"
					bind:value={form.fields.name}
					error={form.errors.name ?? ''}
				></Form.TextInput>
				<Form.TextInput
					title={m.classes_room()}
					name="room"
					id="room"
					type="text"
					bind:value={form.fields.room}
					error={form.errors.room ?? ''}
				></Form.TextInput>
				<Form.SingleSelect
					title={m.classes_type()}
					name="type"
					id="type"
					options={enumToOptions(ClassTypeEnum, m.class_type_enum)}
					bind:value={form.fields.type}
					error={form.errors.type ?? ''}
				></Form.SingleSelect>
				<Form.SingleSelect
					title={m.classes_studyform()}
					name="studyForm"
					id="studyForm"
					options={enumToOptions(StudyFormEnum, m.study_form_enum)}
					bind:value={form.fields.studyForm}
					error={form.errors.studyForm ?? ''}
				></Form.SingleSelect>
				<Form.SingleSelect
					title={m.classes_day()}
					name="day"
					id="day"
					options={enumToOptions(WeekDayEnum, m.week_day_enum)}
					bind:value={form.fields.day}
					error={form.errors.day ?? ''}
				></Form.SingleSelect>
				<Form.SingleSelect
					title={m.classes_weekparity()}
					name="weekParity"
					id="weekParity"
					options={enumToOptions(WeekParityEnum, m.week_parity_enum)}
					bind:value={form.fields.weekParity}
					error={form.errors.weekParity ?? ''}
				></Form.SingleSelect>
				{#if form.fields.weekParity === WeekParityEnum.CUSTOM}
					<CustomDatesField
						rows={customDateRows}
						{locale}
						error={typeof form.errors.customDates === 'string'
							? form.errors.customDates
							: undefined}
						onAdd={addCustomDate}
						onRemove={removeCustomDate}
					></CustomDatesField>
				{/if}
				<Form.TextInput
					title={m.classes_studentslimit()}
					name="studentLimit"
					id="studentLimit"
					type="number"
					bind:value={form.fields.studentLimit}
					error={form.errors.studentLimit ?? ''}
				></Form.TextInput>
				<Form.TextInput
					title={m.classes_timefrom()}
					name="timeFrom"
					id="timeFrom"
					type="text"
					bind:value={form.fields.timeFrom}
					error={form.errors.timeFrom ?? ''}
				></Form.TextInput>
				<Form.TextInput
					title={m.classes_timeto()}
					name="timeTo"
					id="timeTo"
					type="text"
					bind:value={form.fields.timeTo}
					error={form.errors.timeTo ?? ''}
				></Form.TextInput>
			</div>
			<div class="flex flex-col gap-4 p-2">
				<h3>{m.import_options()}:</h3>
				<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
					<Form.TextInput
						title={m.class_import_code()}
						name="import_code"
						id="impot_code"
						bind:value={form.fields.importOptions.code}
						error={((form.errors.importOptions as Form.ErrorObject) ?? {}).code ?? ''}
					></Form.TextInput>
				</div>
			</div>
		</Form.Root>

		{#if staticResourceData}
			<div>
				<div class="flex flex-row justify-between">
					<h1 class="mb-8 text-2xl">Tutors</h1>
					<div class="flex gap-2">
						<Dialog.Root bind:open={dialogOpen}>
							<Dialog.Trigger class={buttonVariants({ variant: 'outline' })}
								>{m.classes_addtutor()}</Dialog.Trigger
							>
							{#if dialogOpen}
								<UserAddDialog
									defaultRole="TUTOR"
									endpoint={`api/v2/courses/${params.courseId}/classes/${params.classId}/tutors`}
								></UserAddDialog>
							{/if}
						</Dialog.Root>
					</div>
				</div>
				<TutorView bind:tutors={staticResourceData.data.tutors}></TutorView>
			</div>
		{/if}
	{/await}
</div>
