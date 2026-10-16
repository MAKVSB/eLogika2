<script lang="ts">
	import * as Table from '../ui/table';
	import * as Form from '../ui/form';
	import { m } from '$lib/paraglide/messages';
	import { QuestionFormatEnum, type FileDTO, type TestInstanceQuestionDTO } from '$lib/api_types';
	import { intToLabel } from '$lib/utils';
	import RecognizerFiles from './RecognizerFiles.svelte';

	let {
		instanceId,
		questions,
		editable,
		showCorrect,
		recognizerFiles,
		fileToken,
	}: {
		instanceId: number;
		questions: TestInstanceQuestionDTO[];
		editable: boolean;
		showCorrect: boolean;
		recognizerFiles: FileDTO[];
		fileToken: string;
	} = $props();

	let isPercentagePresent = $derived.by(() => {
		for (const question of questions) {
			if (question.questionFormat == QuestionFormatEnum.OPEN) {
				return true;
			}
		}
		return false;
	});

	let maxAnswerCount = $derived.by(() => {
		let answerCount = 1;

		for (const question of questions) {
			if (question.questionFormat == QuestionFormatEnum.ABCD) {
				if (question.answers.length > answerCount) {
					answerCount = question.answers.length;
				}
			}
		}
		return answerCount;
	});

	function scrollToQuestion(id: number) {
		const el = document.getElementById('q' + id);
		if (el) {
			const offsetPosition = el.getBoundingClientRect().top + window.pageYOffset - 100;
			window.scrollTo({
				top: offsetPosition,
				behavior: 'smooth',
			});
		}
	}
</script>

<Table.Root>
	<Table.Header>
		<Table.Row>
			<Table.Cell>{m.question()}</Table.Cell>
			<Table.Cell>
				{m.question_title()}
			</Table.Cell>
			{#if isPercentagePresent && maxAnswerCount == 1}
				<Table.Cell>
					{m.instanceeditor_percentage()}
				</Table.Cell>
			{:else}
				{#each { length: maxAnswerCount }, i}
					<Table.Cell>
						{intToLabel(i)}
					</Table.Cell>
				{/each}
			{/if}
		</Table.Row>
	</Table.Header>
	<Table.Body>
		{#each questions as question (question.id)}
			<Table.Row>
				<Table.Cell onclick={() => scrollToQuestion(question.id)}>
					{question.order + 1}
				</Table.Cell>
				<Table.Cell onclick={() => scrollToQuestion(question.id)}>
					{question.title}
				</Table.Cell>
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
					{#each { length: maxAnswerCount }, i}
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
		{#if recognizerFiles && recognizerFiles.length > 0}
			<Table.Row>
				<Table.Cell colspan={50}>
					<RecognizerFiles {recognizerFiles} {instanceId} {fileToken}></RecognizerFiles>
				</Table.Cell>
			</Table.Row>
		{/if}
	</Table.Body>
</Table.Root>
