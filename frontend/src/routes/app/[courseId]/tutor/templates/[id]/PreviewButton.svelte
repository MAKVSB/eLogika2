<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { API } from '$lib/services/api.svelte';
	import { type TemplatePreviewRequest, type TemplatePreviewResponse } from '$lib/api_types';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { m } from '$lib/paraglide/messages';
	import { resolve } from '$app/paths';
	import * as Form from '$lib/components/ui/form';
	import { watch } from 'runed';
	import { page } from '$app/state';

	type ExtendedSegment = TemplatePreviewResponse['blocks'][number]['segments'][number] & {
		failEnough?: boolean;
	};

	type ExtendedBlock = Omit<TemplatePreviewResponse['blocks'][number], 'segments'> & {
		failEnough?: boolean; // Chcete-li hasEnough i na úrovni bloku
		segments: ExtendedSegment[];
	};

	type ExtendedTemplateResponse = Omit<TemplatePreviewResponse, 'blocks'> & {
		blocks: ExtendedBlock[];
	};

	let {
		courseId,
		form,
	}: {
		courseId: string;
		form: any;
	} = $props();

	let loading = $state(true);
	let open = $state(false);
	let data = $state<ExtendedTemplateResponse | undefined>();

	let excluiveVariantsCount = $state(1);

	watch([() => excluiveVariantsCount, () => data], () => {
		recalculateAvailability();
	});
	function recalculateAvailability() {
		if (data) {
			for (const block of data.blocks) {
				block.failEnough = false;
				for (const segment of block.segments) {
					if (segment.questionPool.length < segment.reqQuestionCount * excluiveVariantsCount) {
						segment.failEnough = true;
						block.failEnough = true;
					} else {
						segment.failEnough = false;
					}
				}
			}
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Trigger>
		<Button
			onclick={() => {
				API.request<TemplatePreviewRequest, TemplatePreviewResponse>(
					`/api/v2/courses/${courseId}/templates/preview`,
					{
						method: 'POST',
						body: form.fields,
					},
				).then((res) => {
					data = res;
					loading = false;
				});
			}}>{m.template_preview()}</Button
		>
	</Dialog.Trigger>
	<Dialog.Content>
		<Dialog.Title>{m.template_preview_title()}</Dialog.Title>
		<Dialog.Description class="text-foreground">
			{#if loading}
				<Pageloader></Pageloader>
			{:else if data}
				<Form.TextInput
					title="Počet generovaných variant"
					name="excluiveVariantsCount"
					id="excluiveVariantsCount"
					bind:value={excluiveVariantsCount}
					error=""
				></Form.TextInput>

				{#each data.blocks as block, b_i (b_i)}
					<h2 class="text-2xl {block.failEnough ? 'text-red-500' : ''}">
						{m.template_preview_block()}
						{b_i + 1}:
					</h2>
					<div class="pl-4">
						{#each block.segments as segment, s_i (s_i)}
							<div class={segment.failEnough ? 'text-red-500' : ''}>
								<h3 class="text-xl">{m.template_preview_segment()} {s_i + 1}:</h3>
								<div class="pl-4">
									<p>
										<b>{m.template_preview_requested()}: </b>
										{segment.reqQuestionCount * excluiveVariantsCount}
									</p>
									<p>
										<b>{m.template_preview_available()}: </b>
										{segment.questionPool.length}
									</p>
									<ul class="gap-4 pl-4">
										{#each segment.questionPool as qp (qp.id)}
											<li>
												<a
													target="_blank"
													href={resolve('/app/[courseId]/tutor/questions/[id]', {
														courseId: String(page.params.courseId),
														id: String(qp.id),
													})}
												>
													({qp.id}) {qp.title}
												</a>
											</li>
										{/each}
									</ul>
								</div>
							</div>
						{/each}
					</div>
				{/each}
			{:else}
				{m.template_preview_nodata()}
			{/if}
		</Dialog.Description>
	</Dialog.Content>
</Dialog.Root>
