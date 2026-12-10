<script lang="ts">
	import { resolve } from '$app/paths';
	import {
		CourseUserRoleEnum,
		QuestionFormatEnum,
		type TestInstanceQuestionDTO,
	} from '$lib/api_types';
	import { courseStore } from '$lib/stores';
	import { m } from '$lib/paraglide/messages';
	import TiptapRenderer from '../tiptap-renderer/tiptap-renderer.svelte';
	import Tiptap from '../tiptap/Tiptap.svelte';
	import * as Table from '../ui/table';
	import * as Form from '../ui/form';
	import * as Tooltip from '../ui/tooltip';
	import { formatPoints } from '$lib/utils';

	let {
		question,
		showCorrect,
		editable,
		courseId,
		filesToken,
	}: {
		question: TestInstanceQuestionDTO;
		showCorrect: boolean;
		editable: boolean;
		courseId: string;
		filesToken: string;
	} = $props();

	// The question bank lives under the tutor section, so students must not get a link to it
	// (they'd only hit a permission error, and it reveals the internal question ID).
	let canOpenQuestion = $derived(
		courseStore.activeRole == CourseUserRoleEnum.ADMIN ||
			courseStore.activeRole == CourseUserRoleEnum.TUTOR ||
			courseStore.activeRole == CourseUserRoleEnum.GARANT,
	);

	function IPointsToFloat(points: number, round: boolean = false) {
		return round
			? formatPoints(points / 100000, { minDecimals: 2 })
			: formatPoints(points / 100000, { maxDecimals: 5 });
	}
</script>

<div class="hover:bg-accent relative flex flex-col gap-4 border p-4" id={'q' + question.id}>
	<div>
		<h2 class="text-xl">
			{#if canOpenQuestion}
				<a
					href={resolve('/app/[courseId]/tutor/questions/[id]', {
						courseId: courseId,
						id: String(question.questionId),
					})}
					class="underline"
				>
					{m.question()}
					{question.order + 1}
				</a>
			{:else}
				{m.question()}
				{question.order + 1}
			{/if}
		</h2>
		<div class="absolute top-0 right-0 border-b-2 border-l-2 px-2 py-1 text-xl">
			<Tooltip.Provider>
				<Tooltip.Root>
					<Tooltip.Trigger class="text-left">
						<span>{IPointsToFloat(question.iPointsEarned, true)}</span>
						/
						<span>{IPointsToFloat(question.iPointsMax, true)}</span>
					</Tooltip.Trigger>
					<Tooltip.Content>
						<span>{IPointsToFloat(question.iPointsEarned)}</span>
						/
						<span>{IPointsToFloat(question.iPointsMax)}</span>
					</Tooltip.Content>
				</Tooltip.Root>
			</Tooltip.Provider>
		</div>
		{#if question.content}
			<TiptapRenderer jsonContent={question.content} {courseId} {filesToken}></TiptapRenderer>
		{/if}
	</div>
	{#if question.questionFormat == QuestionFormatEnum.ABCD}
		<div>
			<h2 class="text-xl">{m.answers()}</h2>
			<Table.Root>
				<Table.Body>
					{#each question.answers as answer (answer.id)}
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
									<TiptapRenderer jsonContent={answer.content} {courseId} {filesToken}
									></TiptapRenderer>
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
			<Tiptap value={question.textAnswer} disabled {courseId} {filesToken}></Tiptap>
		</div>
		<div>
			<Form.TextInput
				title={m.testinstance_tutor_answer_percentage()}
				name="q{question.id}"
				id="q{question.id}"
				type="number"
				step="0.01"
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
					{#each question.openAnswers?.filter((a) => a.correct) ?? [] as correctAnswer (correctAnswer.id)}
						{#if correctAnswer.content}
							<li>
								<TiptapRenderer jsonContent={correctAnswer.content} {courseId} {filesToken}
								></TiptapRenderer>
							</li>
						{/if}
					{/each}
				</ol>
			</div>
			<div>
				<h2 class="text-xl">{m.testinstance_editor_answers_incorrect()}</h2>
				<ol class="ml-8 list-decimal">
					{#each question.openAnswers?.filter((a) => a.correct) ?? [] as incorrectAnswer (incorrectAnswer.id)}
						{#if incorrectAnswer.content}
							<li>
								<TiptapRenderer jsonContent={incorrectAnswer.content} {courseId} {filesToken}
								></TiptapRenderer>
							</li>
						{/if}
					{/each}
				</ol>
			</div>
		{/if}
	{/if}
</div>
