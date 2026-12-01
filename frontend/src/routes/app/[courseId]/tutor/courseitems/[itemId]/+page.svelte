<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import { page } from '$app/state';
	import {
		StudyFormEnum,
		CourseItemTypeEnum,
		QuestionTypeEnum,
		type CourseItemInsertRequest,
		type CourseItemInsertResponse,
		type CourseItemGetByIdResponse,
		type CourseItemUpdateRequest,
		type CourseItemUpdateResponse,
		CourseUserRoleEnum,
		EvaluateByAttemptEnum,
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { TipTapDefaultContent } from '$lib/constants';
	import type { ErrorObject } from '$lib/components/ui/form/types';
	import CourseItems from '../CourseItems/CourseItems.svelte';
	import { CourseItemInsertRequestSchema, CourseItemUpdateRequestSchema } from '$lib/schemas';
	import TestItem from './TestItem.svelte';
	import ActivityItem from './ActivityItem.svelte';
	import GroupItem from './GroupItem.svelte';
	import { courseStore } from '$lib/stores';
	import { enumToOptions } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';
	import { z } from 'zod/v4';
	import CourseitemResultExport from '$lib/components/courseitem-result-export.svelte';
	import * as Alert from '$lib/components/ui/alert/index.js';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';

	let { data, params } = $props();
	let toNewQuestion = $state(false);

	function parseStudyFormEnum(str: string | null): StudyFormEnum {
		if (str && str == StudyFormEnum.COMBINED) {
			return StudyFormEnum.COMBINED;
		} else if (str && str == StudyFormEnum.FULLTIME) {
			return StudyFormEnum.FULLTIME;
		} else {
			return StudyFormEnum.FULLTIME;
		}
	}

	function parseItemTypeEnum(str: string | null): CourseItemTypeEnum {
		if (str && str == CourseItemTypeEnum.TEST) {
			return CourseItemTypeEnum.TEST;
		} else if (str && str == CourseItemTypeEnum.ACTIVITY) {
			return CourseItemTypeEnum.ACTIVITY;
		} else if (str && str == CourseItemTypeEnum.GROUP) {
			return CourseItemTypeEnum.GROUP;
		} else {
			return CourseItemTypeEnum.TEST;
		}
	}

	function parseParentData(): number | undefined {
		const parentId = page.url.searchParams.get('parentId');
		if (!parentId) {
			return undefined;
		}
		const parentIdNum = Number(parentId);
		if (isNaN(parentIdNum)) {
			return undefined;
		}
		return parentIdNum;
	}

	$effect(() => {
		if (data.courseItem) {
			data.courseItem
				.then((data) => setResult(data))
				.catch((err) => {
					console.error(err);
					toast.error('Failed to load question');
				});
		} else {
			form.fields = defaultFormData();
		}
	});

	function defaultFormData(): CourseItemUpdateRequest & CourseItemInsertRequest {
		const type = parseItemTypeEnum(page.url.searchParams.get('type'));
		const studyForm = parseStudyFormEnum(page.url.searchParams.get('studyForm'));
		const formData: CourseItemUpdateRequest & CourseItemInsertRequest = {
			version: 0,
			name: '',
			type: type,
			pointsMin: 0,
			pointsMax: 0,
			mandatory: true,
			studyForm: studyForm,
			maxAttempts: 1,
			allowNegative: false,
			managedBy:
				courseStore.activeRole == CourseUserRoleEnum.TUTOR
					? CourseUserRoleEnum.TUTOR
					: CourseUserRoleEnum.GARANT,
			evaluateByAttempt: EvaluateByAttemptEnum.LAST,
			includeInResults: !(courseStore.activeRole != CourseUserRoleEnum.GARANT),
		};

		const parentId = parseParentData();
		if (parentId) {
			formData.parentId = parentId;
		}

		switch (type) {
			case CourseItemTypeEnum.ACTIVITY:
				formData.activityDetail = {
					description: TipTapDefaultContent,
					expectedResult: TipTapDefaultContent,
				};
				break;
			case CourseItemTypeEnum.TEST:
				formData.testDetail = {
					testType: QuestionTypeEnum.EXAM,
					testTemplateId: 0,
					timeLimit: 60,
					showTest: false,
					showCorrectness: false,
					allowOffline: false,
					isPaper: false,
					ipRanges: '',
					rrweb: false,
				};
				break;
			case CourseItemTypeEnum.GROUP:
				formData.groupDetail = {
					choice: false,
					chooseMin: 1,
					chooseMax: 1,
				};
				break;
			default:
				break;
		}
		return formData;
	}
	let form = $state(
		Form.createForm(
			z.object({
				...CourseItemInsertRequestSchema.shape,
				...CourseItemUpdateRequestSchema.shape,
			}),
			defaultFormData(),
		),
	);

	function setResult(
		res: CourseItemGetByIdResponse | CourseItemInsertResponse | CourseItemUpdateResponse,
	) {
		if (toNewQuestion) {
			window.location.reload();
		}

		form.fields = res.data;
		savedPointsMax = res.data.pointsMax;
		isEditable = res.data.isEditable;
		isManagable = res.data.isManagable;
		console.log('Transfering 24');
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(String(res.data.id), {
			replaceState: true,
		});
	}

	async function handleSubmit(): Promise<void> {
		let request;
		if (data.creating) {
			request = API.request<CourseItemInsertRequest, CourseItemInsertResponse>(
				`/api/v2/courses/${params.courseId}/items`,
				{
					method: 'POST',
					body: {
						...form.fields,
						parentId: form.fields.parentId ?? undefined,
					},
				},
			);
		} else {
			request = API.request<CourseItemUpdateRequest, CourseItemUpdateResponse>(
				`/api/v2/courses/${params.courseId}/items/${params.itemId}`,
				{
					method: 'PUT',
					body: {
						...form.fields,
					},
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

	let isEditable = $state(true);
	let isManagable = $state(false);

	// The maximum as it is currently stored. Editing it away from this value is what triggers
	// the server-side recalculation of every already generated test of this item.
	let savedPointsMax = $state<number | null>(null);

	let pointsMaxTriggersRecalculation = $derived(
		!data.creating &&
			form.fields.type == CourseItemTypeEnum.TEST &&
			savedPointsMax !== null &&
			Number.isFinite(Number(form.fields.pointsMax)) &&
			Number(form.fields.pointsMax) !== savedPointsMax,
	);
</script>

{#snippet additionalButtons()}
	{#if isEditable && data.creating}
		<Form.Button
			text={m.create_and_next()}
			textSubmiting={m.create_progress()}
			data-new-version
			isSubmitting={form.isSubmitting}
			onclick={() => {
				toNewQuestion = true;
			}}
		></Form.Button>
	{/if}
{/snippet}

<div class="flex flex-col gap-8">
	{#await data.courseItem}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<Form.Root
			bind:form
			onsubmit={handleSubmit}
			isCreating={data.creating}
			hideDefaultbutton={!isEditable}
			{additionalButtons}
		>
			<div class="flex flex-col gap-4 p-2">
				<div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
					<Form.TextInput
						title={m.courseitem_name()}
						name="name"
						id="name"
						type="text"
						class="col-span-3"
						bind:value={form.fields.name}
						error={form.errors.name ?? ''}
						disabled={!isEditable}
					></Form.TextInput>
					<Form.SingleSelect
						title={m.course_item_managedby()}
						name="managedBy"
						id="managedBy"
						bind:value={form.fields.managedBy}
						error={form.errors.managedBy}
						options={[
							{
								value: CourseUserRoleEnum.GARANT,
								display: m.evaluate_by_attempt_enum({ value: CourseUserRoleEnum.GARANT }),
							},
							{
								value: CourseUserRoleEnum.TUTOR,
								display: m.evaluate_by_attempt_enum({ value: CourseUserRoleEnum.TUTOR }),
							},
						]}
						disabled={!isEditable}
					></Form.SingleSelect>
				</div>
				<div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
					<Form.TextInput
						title={m.courseitem_min_points()}
						name="pointsMin"
						id="pointsMin"
						type="number"
						bind:value={form.fields.pointsMin}
						error={form.errors.pointsMin ?? ''}
						disabled={!isEditable}
					></Form.TextInput>
					<Form.TextInput
						title={m.courseitem_max_points()}
						name="pointsMax"
						id="pointsMax"
						type="number"
						bind:value={form.fields.pointsMax}
						error={form.errors.pointsMax ?? ''}
						disabled={!isEditable}
					></Form.TextInput>
					<Form.Checkbox
						title={m.courseitem_allownegative()}
						name="allowNegative"
						id="allowNegative"
						bind:value={form.fields.allowNegative}
						error={form.errors.allowNegative}
						disabled={!isEditable}
					></Form.Checkbox>
					<Form.SingleSelect
						title={m.courseitem_evaluatebyattempt()}
						name="evaluateByAttempt"
						id="evaluateByAttempt"
						bind:value={form.fields.evaluateByAttempt}
						error={form.errors.evaluateByAttempt}
						options={enumToOptions(EvaluateByAttemptEnum, m.evaluate_by_attempt_enum)}
						disabled={!isEditable}
					></Form.SingleSelect>
				</div>
				{#if pointsMaxTriggersRecalculation}
					<Alert.Root variant="yellow">
						<TriangleAlertIcon />
						<Alert.Description>
							{m.courseitem_max_points_recalculation_warning()}
						</Alert.Description>
					</Alert.Root>
				{/if}
				<div class="grid grid-cols-4 gap-4">
					<Form.TextInput
						title={m.courseitem_maxattempts()}
						name="maxAttempts"
						id="maxAttempts"
						type="number"
						class="col-span-2"
						bind:value={form.fields.maxAttempts}
						error={form.errors.maxAttempts ?? ''}
						disabled={!isEditable}
					></Form.TextInput>
					<Form.Checkbox
						title={m.course_item_mandatory()}
						name="mandatory"
						id="mandatory"
						bind:value={form.fields.mandatory}
						error={form.errors.mandatory}
						disabled={!isEditable}
					></Form.Checkbox>
					<Form.Checkbox
						title={m.course_item_includeinsum()}
						name="includeInResults"
						id="includeInResults"
						bind:value={form.fields.includeInResults}
						error={form.errors.includeInResults}
						disabled={!isEditable || courseStore.activeRole != CourseUserRoleEnum.GARANT}
					></Form.Checkbox>
				</div>
				{#if form.fields.testDetail && form.fields.type == CourseItemTypeEnum.TEST}
					<TestItem
						bind:fields={form.fields.testDetail}
						errors={(form.errors.testDetail ?? {}) as ErrorObject}
						disabled={!isEditable}
					></TestItem>
				{:else if form.fields.activityDetail && form.fields.type == CourseItemTypeEnum.ACTIVITY}
					<ActivityItem
						bind:fields={form.fields.activityDetail}
						errors={(form.errors.activityDetail ?? {}) as ErrorObject}
						disabled={!isEditable}
						courseId={params.courseId}
						filesToken={staticResourceData?.data.filesToken ?? ''}
					></ActivityItem>
				{:else if form.fields.groupDetail && form.fields.type == CourseItemTypeEnum.GROUP}
					<GroupItem
						bind:fields={form.fields.groupDetail}
						errors={(form.errors.groupDetail ?? {}) as ErrorObject}
						disabled={!isEditable}
					></GroupItem>
				{/if}
			</div>
		</Form.Root>
		{#if staticResourceData}
			{#if form.fields.type == CourseItemTypeEnum.GROUP}
				<CourseItems
					canGroup={!!form.fields.parentId}
					courseId={params.courseId}
					parentId={staticResourceData?.data.id}
					mode={form.fields.studyForm as StudyFormEnum}
					{isManagable}
				></CourseItems>
			{/if}

			{#await data.courseItems then courseItemTree}
				<CourseitemResultExport {courseItemTree} preselectItemID={params.itemId}
				></CourseitemResultExport>
			{/await}
		{/if}
	{/await}
</div>
