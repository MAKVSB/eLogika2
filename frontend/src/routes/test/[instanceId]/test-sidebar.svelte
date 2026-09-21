<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import type { TestInstanceDTO } from '$lib/api_types';
	import { cn } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';

	let {
		questionIndex,
		instanceData,
		changeQuestionCallback,
	}: {
		questionIndex: number;
		instanceData: TestInstanceDTO;
		changeQuestionCallback: (questionOrder: number) => void;
	} = $props();
</script>

<Sidebar.Root class="top-(--header-height) h-[calc(100svh-var(--header-height))]!">
	<Sidebar.Content>
		<Sidebar.Group>
			<Sidebar.GroupLabel>{m.questions()}</Sidebar.GroupLabel>
			<Sidebar.Menu class="grid grid-cols-4">
				{#each instanceData.questions ?? [] as question (question.id)}
					<button
						class={cn(
							'flex aspect-square items-center justify-center border',
							questionIndex == question.order ? 'bg-green-100 dark:bg-green-900' : '',
						)}
						onclick={() => {
							changeQuestionCallback(question.order);
						}}
					>
						{question.order + 1}
					</button>
				{/each}
			</Sidebar.Menu>
		</Sidebar.Group>
		<div class="flex-grow"></div>
	</Sidebar.Content>
</Sidebar.Root>
