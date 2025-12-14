<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import * as Form from '$lib/components/ui/form';
	import { toast } from 'svelte-sonner';
	import { API } from '$lib/services/api.svelte';
	import {
		type TestInstanceDTO,
		type TestInstanceTutorSaveRequest,
		type TestInstanceTutorSaveResponse,
		CourseUserRoleEnum,
		QuestionFormatEnum,
		TestInstanceStateEnum
	} from '$lib/api_types';
	import { page } from '$app/state';
	import { Label } from '$lib/components/ui/label';
	import DateRangeField from '$lib/components/ui/date-range-field/date-range-field.svelte';
	import { displayUserName, enumToOptions, intToLabel } from '$lib/utils';
	import TiptapRenderer from '$lib/components/tiptap-renderer/tiptap-renderer.svelte';
	import Tiptap from '$lib/components/tiptap/Tiptap.svelte';
	import { m } from '$lib/paraglide/messages';
	import { parseAbsoluteToLocal } from '@internationalized/date';
	import GlobalState from '$lib/shared.svelte';
	import * as Collapsible from '$lib/components/ui/collapsible';
	import { Button } from '$lib/components/ui/button';
	import { ChevronsDownIcon, ChevronsRightIcon } from '@lucide/svelte';
	import { invalidateAll } from '$app/navigation';
	import { base } from '$app/paths';

	let {
		instanceData,
		editable
	}: {
		instanceData: TestInstanceDTO;
		editable: boolean;
	} = $props();

	let formErrors = $state();

	let form = {
		errors: {} as Form.ErrorObject,
		isSubmitting: false
	};

	async function handleSubmitCutomValidation() {
		if (!instanceData) {
			return;
		}
		if (instanceData.state != TestInstanceStateEnum.FINISHED) {
			if (!confirm('Saving test instance will transfer in into "finished" state')) {
				return;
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
									selected: a.selected
								};
							})
						};
					}),
					bonusPoints: instanceData.bonusPoints,
					bonusPointsReason: instanceData.bonusPointsReason
				}
			}
		)
			.then(() => {
				invalidateAll();
				toast.success('Instance saved, test re-evaluated');
			})
			.catch(() => {});
	}

	let showCorrect = $state(false);
	let showRecogniserFiles = $state(false);

	let timeRange = $derived({
		start: parseAbsoluteToLocal(instanceData.startedAt),
		end: parseAbsoluteToLocal(instanceData.endedAt ?? instanceData.endsAt)
	});

	let isPercentagePresent = $derived.by(() => {
		for (const question of instanceData.questions ?? []) {
			if (question.questionFormat == QuestionFormatEnum.OPEN) {
				return true;
			}
		}
		return false;
	});

	let maxAnswerCount = $derived.by(() => {
		let answerCount = 1;

		for (const question of instanceData.questions ?? []) {
			if (question.questionFormat == QuestionFormatEnum.ABCD) {
				if (question.answers.length > answerCount) {
					answerCount = question.answers.length;
				}
			}
		}
		return answerCount;
	});

	let hasTitle: boolean = $derived.by(() => {
		for (const question of instanceData.questions ?? []) {
			if (question.title) {
				return true;
			}
		}
		return false;
	});

	let scrollToQuestion = (id: number) => {
		const el = document.getElementById('q' + id);
		if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
	};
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
		<div class="flex flex-col gap-2">
			<Label>{m.testinstance_activetime()}</Label>
			<DateRangeField value={timeRange} granularity="minute" disabled></DateRangeField>
		</div>
		<Form.SingleSelect
			title={m.testinstance_status()}
			id="state"
			name="state"
			bind:value={instanceData.state}
			options={enumToOptions(TestInstanceStateEnum, m.test_instance_state_enum)}
			error=""
			disabled
		></Form.SingleSelect>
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
				innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl {instanceData.points +
					instanceData.points >=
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
		<Table.Root>
			<Table.Header>
				<Table.Row>
					<Table.Cell>{m.question()}</Table.Cell>
					{#if hasTitle}
						<Table.Cell>
							{m.question_title()}
						</Table.Cell>
					{/if}
					{#if isPercentagePresent && maxAnswerCount == 1}
						<Table.Cell>
							{m.instanceeditor_percentage()}
						</Table.Cell>
					{:else}
						{#each { length: maxAnswerCount } as _, i}
							<Table.Cell>
								{intToLabel(i)}
							</Table.Cell>
						{/each}
					{/if}
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each instanceData.questions ?? [] as question}
					<Table.Row>
						<Table.Cell onclick={() => scrollToQuestion(question.id)}>
							{question.order + 1}
						</Table.Cell>
						{#if hasTitle}
							<Table.Cell onclick={() => scrollToQuestion(question.id)}>
								{question.title}
							</Table.Cell>
						{/if}
						{#if question.questionFormat == QuestionFormatEnum.OPEN}
							<Table.Cell colspan={maxAnswerCount}>
								<Form.TextInput
									name="q{question.id}"
									id="q{question.id}"
									bind:value={question.textAnswerPercentage}
									disabled={!editable}
									onchange={() => {
										question.textAnswerReviewed = true;
									}}
									error=""
								></Form.TextInput>
							</Table.Cell>
						{:else if question.questionFormat == QuestionFormatEnum.ABCD}
							{#each { length: maxAnswerCount } as _, i}
								<Table.Cell>
									<Form.Checkbox
										innerClass={showCorrect && question.answers[i].correct
											? 'bg-green-500 data-[state=checked]:bg-green-500 dark:bg-green-500 dark:data-[state=checked]:bg-green-500'
											: ''}
										name="q{question.id}-a{question.answers[i].id}"
										id="q{question.id}-a{question.answers[i].id}"
										bind:value={question.answers[i].selected}
										disabled={!editable}
										error=""
									></Form.Checkbox>
								</Table.Cell>
							{/each}
						{/if}
					</Table.Row>
				{:else}
					<Table.Row>
						<Table.Cell>{m.no_questions()}</Table.Cell>
					</Table.Row>
				{/each}
				{#if instanceData.recognizerFiles.length != 0}
					<Table.Row>
						<Table.Cell colspan={50}>
							<Collapsible.Root bind:open={showRecogniserFiles}>
								<Collapsible.Trigger>
									<Button variant="default">
										{#if showRecogniserFiles}
											<ChevronsDownIcon />
										{:else}
											<ChevronsRightIcon />
										{/if}
										{m.testinstance_editor_recognizer_toggle({ open: String(showRecogniserFiles) })}
									</Button>
								</Collapsible.Trigger>
								<Collapsible.Content class="pt-4 ml-4">
									<div class="flex gap-4 overflow-x-scroll">
										{#each instanceData.recognizerFiles as recognizerFile}
											<img
												src={import.meta.env.VITE_API_URL +
													'/api/v2/files/' +
													recognizerFile.storedName}
												alt="Test answer sheet"
												style="height: 40rem"
												class="my-4 max-h-[40rem]"
											/>
										{/each}
									</div>
								</Collapsible.Content>
							</Collapsible.Root>
						</Table.Cell>
					</Table.Row>
				{/if}
			</Table.Body>
		</Table.Root>
	{/if}
	{#if GlobalState.activeRole == CourseUserRoleEnum.ADMIN || GlobalState.activeRole == CourseUserRoleEnum.TUTOR || GlobalState.activeRole == CourseUserRoleEnum.GARANT}
		<Form.Button text={m.save()} textSubmiting={m.save_progress()}></Form.Button>
	{/if}
	{#if instanceData.showContent}
		<div>
			{#each instanceData.questions ?? [] as question}
				<div class="flex flex-col gap-4 p-4 border" id={'q' + question.id}>
					<div>
						<h2 class="text-xl">
							<a
								href="{base}/app/{page.params.courseId}/tutor/questions/{question.questionId}"
								class="underline"
							>
								{m.question()}
								{question.order + 1}
							</a>
						</h2>
						{#if question.content}
							<TiptapRenderer jsonContent={question.content}></TiptapRenderer>
						{/if}
					</div>
					{#if question.questionFormat == QuestionFormatEnum.ABCD}
						<div>
							<h2 class="text-xl">{m.answers()}</h2>
							<Table.Root>
								<Table.Body>
									{#each question.answers as answer}
										<Table.Row>
											<Table.Cell style="width: 60px;">
												<Form.Checkbox
													innerClass={showCorrect && answer.correct
														? 'bg-green-500 data-[state=checked]:bg-green-500 dark:bg-green-500 dark:data-[state=checked]:bg-green-500'
														: ''}
													name="q{question.id}-a{answer.id}"
													id="q{question.id}-a{answer.id}"
													bind:value={answer.selected}
													disabled={!editable}
													error=""
												></Form.Checkbox>
											</Table.Cell>
											<Table.Cell>
												{#if answer.content}
													<TiptapRenderer jsonContent={answer.content}></TiptapRenderer>
												{/if}
											</Table.Cell>
										</Table.Row>
									{/each}
								</Table.Body>
							</Table.Root>
						</div>
					{:else if question.questionFormat == QuestionFormatEnum.OPEN}
						<div>
							<h2 class="text-xl">{m.answer()}</h2>
							<Tiptap value={question.textAnswer} disabled></Tiptap>
						</div>
						<div>
							<Form.TextInput
								title={m.testinstance_tutor_answer_percentage()}
								name="q{question.id}"
								id="q{question.id}"
								bind:value={question.textAnswerPercentage}
								disabled={!editable}
								onchange={() => {
									question.textAnswerReviewed = true;
								}}
								error=""
							></Form.TextInput>
						</div>
						{#if showCorrect}
							<div class="relative">
								<h2 class="text-xl">{m.testinstance_editor_answers_correct()}</h2>
								<ol class="ml-8 list-decimal">
									{#each question.openAnswers?.filter((a) => a.correct) ?? [] as correctAnswer}
										{#if correctAnswer.content}
											<li>
												<TiptapRenderer jsonContent={correctAnswer.content}></TiptapRenderer>
											</li>
										{/if}
									{/each}
								</ol>
							</div>
							<div>
								<h2 class="text-xl">{m.testinstance_editor_answers_incorrect()}</h2>
								<ol class="ml-8 list-decimal">
									{#each question.openAnswers?.filter((a) => a.correct) ?? [] as correctAnswer}
										{#if correctAnswer.content}
											<li>
												<TiptapRenderer jsonContent={correctAnswer.content}></TiptapRenderer>
											</li>
										{/if}
									{/each}
								</ol>
							</div>
						{/if}
					{/if}
				</div>
			{/each}
		</div>
	{/if}
	{#if GlobalState.activeRole == CourseUserRoleEnum.ADMIN || GlobalState.activeRole == CourseUserRoleEnum.TUTOR || GlobalState.activeRole == CourseUserRoleEnum.GARANT}
		<Form.Button text={m.save()} textSubmiting={m.save_progress()}></Form.Button>
	{/if}
</Form.Root>
