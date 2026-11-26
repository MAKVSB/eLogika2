<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import * as Form from '$lib/components/ui/form';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import {
		CourseItemTypeEnum,
		CourseUserRoleEnum,
		StudyFormEnum,
		type AutoBonusAsssignmentDTO,
		type AutoBonusAsssignmentUpdateRequest,
		type AutoBonusAsssignmentUpdateResponse,
		type AutoBonusSetCourseItemsRequest,
		type AutoBonusSetCourseItemsResponse,
		type CourseItemDTO,
	} from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { AutoBonusAsssignmentUpdateRequestSchema } from '$lib/schemas';
	import { AutoBonusSetCourseItemsRequestSchema } from '$lib/schemas_static';
	import { courseStore } from '$lib/stores';
	import { tableConfig } from './schema.svelte.js';
	import { DataTable } from '$lib/components/ui/data-table/index.js';
	import {
		FileDropZone,
		MEGABYTE,
		type FileDropZoneProps,
	} from '$lib/components/ui/file-drop-zone';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Label } from '$lib/components/ui/label/index.js';

	let { data, params } = $props();

	let updateCounter = $state(0);

	$effect(() => {
		if (data.bonusPoints) {
			data.bonusPoints
				.then((data) => {
					form.fields.updated = {};
					metadata = data.items;
				})
				.catch(() => {});
		} else {
			form.fields = defaultFormData;
		}
	});

	$effect(() => {
		if (data.settings) {
			data.settings
				.then((data) => {
					courseItemsForm.fields.courseItemIds = data.courseItemIds.map((val) => String(val));
				})
				.catch(() => {});
		} else {
			courseItemsForm.fields = defaultCourseItemsFormData;
		}
	});

	function recursiveMap(items: CourseItemDTO[], previous: string = ''): Form.SelectOptions {
		return items.map((row) => {
			const display = previous != '' ? previous + ' -> ' + row.name : row.name;
			return {
				value: String(row.id),
				display: display,
				childs: recursiveMap(row.children, display),
				enabled: row.type != CourseItemTypeEnum.GROUP,
			};
		});
	}

	let options = $state<Form.SelectOptions>([]);
	$effect(() => {
		data.courseItems.then((data) => {
			let fulltime: CourseItemDTO[] = [];
			let combined: CourseItemDTO[] = [];
			data.items.forEach((element) => {
				if (element.studyForm == StudyFormEnum.COMBINED) {
					combined.push(element);
				} else {
					fulltime.push(element);
				}
			});

			options = [
				{
					value: 'group-fulltime',
					display: m.study_form_enum({ value: StudyFormEnum.FULLTIME }),
					enabled: false,
					childs: recursiveMap(fulltime, m.study_form_enum({ value: StudyFormEnum.FULLTIME })),
				},
				{
					value: 'group-combined',
					display: m.study_form_enum({ value: StudyFormEnum.COMBINED }),
					enabled: false,
					childs: recursiveMap(combined, m.study_form_enum({ value: StudyFormEnum.COMBINED })),
				},
			];
		});
	});

	let metadata = $state<AutoBonusAsssignmentDTO[]>([]);

	const defaultFormData: {
		updated: { [key: number]: number };
		forceRecalculation: false;
	} = {
		updated: {},
		forceRecalculation: false,
	};

	let form = $state(Form.createForm(AutoBonusAsssignmentUpdateRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<void> {
		let request = API.request<
			AutoBonusAsssignmentUpdateRequest,
			AutoBonusAsssignmentUpdateResponse
		>(`/api/v2/courses/${params.courseId}/autobonus`, {
			method: 'PUT',
			body: form.fields,
		});

		return request.then(() => {
			toast.success(m.toast_success_saved());
		});
	}

	const defaultCourseItemsFormData: {
		courseItemIds: string[];
	} = {
		courseItemIds: [],
	};

	let courseItemsForm = $state(
		Form.createForm(AutoBonusSetCourseItemsRequestSchema, defaultCourseItemsFormData),
	);

	async function settingsHandleSubmit(): Promise<void> {
		let request = API.request<AutoBonusSetCourseItemsRequest, AutoBonusSetCourseItemsResponse>(
			`/api/v2/courses/${params.courseId}/autobonus/settings`,
			{
				method: 'PUT',
				body: {
					courseItemIds: courseItemsForm.fields.courseItemIds.map((val) => Number(val)),
				},
			},
		);

		return request.then(() => {
			toast.success(m.toast_success_saved());
		});
	}

	let canSelectItems = $derived(
		courseStore.activeRole &&
			[CourseUserRoleEnum.ADMIN, CourseUserRoleEnum.GARANT].includes(courseStore.activeRole),
	);

	const pointsColumn = tableConfig.columns.find((c) => c.id == 'points');
	if (pointsColumn) {
		pointsColumn.meta = {
			...(pointsColumn.meta ?? {}),
			clickEventHandler: async (event: string, id: number, value: any) => {
				switch (event) {
					case 'pointsAssign':
						form.fields.updated[id] = value;
				}

				return true;
			},
		};
	}

	let errors = $state<string[]>([]);

	const onUpload: FileDropZoneProps['onUpload'] = async (files) => {
		await Promise.allSettled(files.map((file) => uploadFile(file)));
	};

	const uploadFile = async (file: File) => {
		const reader = new FileReader();

		reader.onload = (event: ProgressEvent<FileReader>) => {
			const text = event.target?.result as string;

			// split into lines and remove empty ones
			const lines = text.split(/\r?\n/).filter((l) => l.trim() !== '');
			if (lines.length === 0) {
				return;
			}

			const separator = ';';

			for (const line of lines) {
				const parts = line.split(separator).map((x) => x.trim());

				const login = parts[0];
				const points = Number(parts[1].replace(',', '.'));

				if (!login || isNaN(points)) {
					console.warn('Invalid data:', line);
					continue;
				}

				let foundUserInd = metadata.findIndex(
					(user) => user.student.username.toLowerCase() == login.toLowerCase(),
				);
				if (foundUserInd >= 0) {
					if (metadata[foundUserInd].points != points) {
						metadata[foundUserInd].points = points;
						if (form.fields.updated) {
							form.fields.updated[metadata[foundUserInd].studentId] = points;
						}
					}
				} else {
					errors.push(line);
				}
			}
			updateCounter++;
		};

		reader.readAsText(file, 'UTF-8');
	};

	async function forceSave(): Promise<void> {
		let request = API.request<
			AutoBonusAsssignmentUpdateRequest,
			AutoBonusAsssignmentUpdateResponse
		>(`/api/v2/courses/${params.courseId}/autobonus`, {
			method: 'PUT',
			body: {
				forceRecalculation: true,
			},
		});

		return request.then(() => {
			toast.success(m.toast_success_bonus());
		});
	}
</script>

{#snippet customButtons()}
	<Button onclick={() => forceSave()}>
		{m.bonus_force_recalculation()}
	</Button>
{/snippet}

{#await data.bonusPoints}
	<Pageloader></Pageloader>
{:then}
	<div class="flex flex-row justify-between">
		<h1 class="mb-8 text-2xl">{m.autobonus_point_title()}:</h1>
	</div>

	<Form.Root
		form={courseItemsForm}
		onsubmit={settingsHandleSubmit}
		isCreating={false}
		hideDefaultbutton={!canSelectItems}
		class="mb-8"
	>
		<Form.MultiSelect
			title={m.bonus_items_select()}
			id="courseItemSelect"
			name="courseItemSelect"
			classInner="w-full"
			{options}
			bind:value={courseItemsForm.fields.courseItemIds as unknown[] as string[]}
			error={courseItemsForm.errors.courseItemIds}
			placeholder={m.bonus_items_select_placeholder()}
			disabled={!canSelectItems}
		></Form.MultiSelect>
	</Form.Root>

	<Form.Root
		bind:form
		onsubmit={handleSubmit}
		class="mb-8 flex flex-col gap-8"
		additionalButtons={customButtons}
	>
		<div class="flex flex-col gap-2">
			<Label>{m.bonus_upload()}</Label>
			<FileDropZone {onUpload} maxFileSize={MEGABYTE} accept="text/csv"></FileDropZone>
			<div class="text-red-500">
				{#if errors.length != 0}
					{m.bonus_upload_failed()}:
					{#each errors as error (error)}
						<p>{error}</p>
					{/each}
				{/if}
			</div>
		</div>
	</Form.Root>
	<Form.Root
		bind:form
		onsubmit={handleSubmit}
		class="mb-8 flex flex-col gap-8"
		additionalButtons={customButtons}
	>
		<div class="flex flex-col gap-2">
			{#key updateCounter}
				<Label>{m.bonus_set_manually()}</Label>
				<DataTable data={metadata} rowCount={metadata.length} {...tableConfig}></DataTable>
			{/key}
		</div>
	</Form.Root>
{/await}
