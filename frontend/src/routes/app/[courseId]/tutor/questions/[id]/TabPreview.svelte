<script lang="ts">
	import { QuestionFormatEnum } from '$lib/api_types';
	import TiptapRenderer from '$lib/components/tiptap-renderer/tiptap-renderer.svelte';
	import { m } from '$lib/paraglide/messages';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import type { QuestionUpdateRequest } from '$lib/schemas';

	let {
		question,
		courseId,
		filesToken,
	}: {
		question: QuestionUpdateRequest;
		courseId: string | number;
		filesToken: string;
	} = $props();
</script>

<div class="m-4">
	<h2 class="text-2xl">{m.question()}:</h2>
	<div class="border p-2">
		<TiptapRenderer jsonContent={question.content} {courseId} {filesToken}></TiptapRenderer>
		{#if question.questionFormat == QuestionFormatEnum.OPEN && question.includeAnswerSpace}
			<br /><br /><br /><br /><br /><br /><br />
		{/if}
	</div>
	{#if question.questionFormat == QuestionFormatEnum.ABCD}
		<h2 class="text-2xl">{m.answers()}:</h2>
		<div class="flex flex-col gap-4">
			<Table.Root>
				<Table.Body>
					{#each question.answers as answer (answer.id)}
						{#if !answer.deleted}
							<Table.Row>
								<Table.Cell>
									<div class="p-4">
										<Checkbox disabled></Checkbox>
									</div>
								</Table.Cell>
								<Table.Cell class="w-full">
									<TiptapRenderer jsonContent={answer.content} {courseId} {filesToken}
									></TiptapRenderer>
								</Table.Cell>
							</Table.Row>
						{/if}
					{/each}
				</Table.Body>
			</Table.Root>
		</div>
	{/if}
</div>
