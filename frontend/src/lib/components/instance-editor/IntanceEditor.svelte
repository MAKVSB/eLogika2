<script lang="ts">
	import * as Form from '$lib/components/ui/form';
	import { toast } from 'svelte-sonner';
	import { API } from '$lib/services/api.svelte';
	import {
		type TestInstanceDTO,
		type TestInstanceTutorSaveRequest,
		type TestInstanceTutorSaveResponse,
		CourseUserRoleEnum,
		TestInstanceStateEnum,
	} from '$lib/api_types';
	import { page } from '$app/state';
	import { Label } from '$lib/components/ui/label';
	import DateRangeField from '$lib/components/ui/date-range-field/date-range-field.svelte';
	import { displayUserName, enumToOptions } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';
	import { parseAbsoluteToLocal } from '@internationalized/date';
	import GlobalState from '$lib/shared.svelte';
	import { invalidateAll } from '$app/navigation';
	import QuestionDetail from './QuestionDetail.svelte';
	import AnswerSheetSummary from './AnswerSheetSummary.svelte';
	import { PressedKeys } from 'runed';

	const keys = new PressedKeys();
	keys.onKeys(['Shift'], () => {});

	let {
		instanceData,
		editable,
	}: {
		instanceData: TestInstanceDTO;
		editable: boolean;
	} = $props();

	async function handleSubmitCutomValidation() {
		if (!instanceData) {
			return;
		}
		if (instanceData.state != TestInstanceStateEnum.FINISHED) {
			if (!keys.has('Shift')) {
				if (!confirm('Saving test instance will transfer in into "finished" state')) {
					return;
				}
			}
		}
		// TODO validation

		await API.request<TestInstanceTutorSaveRequest, TestInstanceTutorSaveResponse>(
			`/api/v2/courses/${page.params.courseId}/tests/${page.params.itemId}/instance/${instanceData.id}/tutorsave`,
			{
				method: 'PUT',
				body: {
					questions: (instanceData.questions ?? []).map((q) => {
						return {
							id: q.id,
							textAnswer: q.textAnswer,
							textAnswerReviewed: q.textAnswerReviewed,
							textAnswerPercentage: Number(q.textAnswerPercentage),
							answers: q.answers.map((a) => {
								return {
									id: a.id,
									selected: a.selected,
								};
							}),
						};
					}),
					bonusPoints: instanceData.bonusPoints,
					bonusPointsReason: instanceData.bonusPointsReason,
				},
			},
		)
			.then(() => {
				invalidateAll();
				toast.success(m.toast_success_savedandreevaluated());
			})
			.catch(() => {});
	}

	let showCorrect = $state(false);

	let timeRange = $derived({
		start: instanceData.startedAt ? parseAbsoluteToLocal(instanceData.startedAt) : undefined,
		end:
			instanceData.endedAt || instanceData.endsAt
				? parseAbsoluteToLocal(instanceData.endedAt ?? instanceData.endsAt)
				: undefined,
	});
</script>

<Form.Root onsubmit={handleSubmitCutomValidation} class="flex flex-col gap-4">
	<div class="flex flex-col gap-4">
		<Form.TextInput
			title={m.testinstance_participants()}
			id="participant"
			name="participant"
			value="{displayUserName(instanceData.participant)} ({instanceData.participant.username})"
			disabled
			error=""
		></Form.TextInput>
		<Form.SingleSelect
			title={m.testinstance_status()}
			id="state"
			name="state"
			bind:value={instanceData.state}
			options={enumToOptions(TestInstanceStateEnum, m.test_instance_state_enum)}
			error=""
			disabled
		></Form.SingleSelect>
		<div class="flex flex-col gap-2">
			<Label>{m.testinstance_activetime()}</Label>
			<DateRangeField value={timeRange} granularity="minute" disabled></DateRangeField>
		</div>
		<Form.TextInput
			title={m.testinstance_variant()}
			id="group"
			name="group"
			bind:value={instanceData.group}
			disabled
			error=""
		></Form.TextInput>
		<div class="grid items-end gap-4 {editable ? 'sm:grid-cols-4' : 'sm:grid-cols-3'}">
			<Form.TextInput
				title={m.testinstance_points()}
				id="pointsTotal"
				name="pointsTotal"
				type="number"
				step="0.01"
				innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl {instanceData.pointsTotal >=
				instanceData.pointsMin
					? 'text-green-500'
					: 'text-red-500'}"
				value={instanceData.pointsTotal}
				disabled
				error={!instanceData.pointsFinal ? m.testinstance_points_not_final() : ''}
			></Form.TextInput>
			<Form.TextInput
				title={m.testinstance_testpoints()}
				id="testPoints"
				name="testPoints"
				type="number"
				step="0.01"
				innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl {instanceData.pointsTotal >=
				instanceData.pointsMin
					? 'text-green-500'
					: 'text-red-500'}"
				bind:value={instanceData.points}
				disabled
				error=""
			></Form.TextInput>
			{#if editable}
				<Form.TextInput
					title={m.testinstance_bonuspoints()}
					id="bonusPoints"
					name="bonusPoints"
					type="number"
					step="0.01"
					innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl"
					bind:value={instanceData.bonusPoints}
					disabled={!editable}
					error=""
				></Form.TextInput>
				<Form.TextInput
					title={m.testinstance_autobonuspoints()}
					id="autoBonusPoints"
					name="autoBonusPoints"
					type="number"
					step="0.01"
					innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl"
					bind:value={instanceData.autoBonusPoints}
					disabled
					error=""
				></Form.TextInput>
			{:else}
				<Form.TextInput
					title={m.testinstance_bonuspoints()}
					id="bonusPoints"
					name="bonusPoints"
					type="number"
					step="0.01"
					innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl {instanceData.points +
						instanceData.bonusPoints >=
					instanceData.pointsMin
						? 'text-green-500'
						: ''}"
					value={instanceData.bonusPoints + instanceData.autoBonusPoints}
					disabled={!editable}
					error=""
				></Form.TextInput>
			{/if}
			<Form.TextArea
				title={m.testinstance_bonuspoints_reason()}
				id="bonusPointsReason"
				name="bonusPointsReason"
				class="sm:col-span-4"
				bind:value={instanceData.bonusPointsReason}
				disabled={!editable}
				error=""
			></Form.TextArea>
		</div>
		{#if instanceData.showCorrectness}
			<Form.Checkbox
				title={m.correctanswers_show()}
				name="showcorrect"
				id="showcorrect"
				bind:value={showCorrect}
				error=""
			></Form.Checkbox>
		{/if}
	</div>
	{#if instanceData.questions}
		<AnswerSheetSummary
			instanceId={instanceData.id}
			questions={instanceData.questions}
			{editable}
			{showCorrect}
			recognizerFiles={instanceData.recognizerFiles}
		></AnswerSheetSummary>
	{/if}
	{#if GlobalState.activeRole == CourseUserRoleEnum.ADMIN || GlobalState.activeRole == CourseUserRoleEnum.TUTOR || GlobalState.activeRole == CourseUserRoleEnum.GARANT}
		<Form.Button text={m.save()} textSubmiting={m.save_progress()}></Form.Button>
	{/if}
	{#if instanceData.showContent}
		<div class="flex flex-col gap-4">
			{#each instanceData.questions ?? [] as question (question.id)}
				<QuestionDetail
					{question}
					{showCorrect}
					{editable}
					courseId={String(instanceData.courseId)}
					filesToken={instanceData.filesToken}
				></QuestionDetail>
			{/each}
		</div>
	{/if}
	{#if GlobalState.activeRole == CourseUserRoleEnum.ADMIN || GlobalState.activeRole == CourseUserRoleEnum.TUTOR || GlobalState.activeRole == CourseUserRoleEnum.GARANT}
		<Form.Button text={m.save()} textSubmiting={m.save_progress()}></Form.Button>
	{/if}
</Form.Root>
