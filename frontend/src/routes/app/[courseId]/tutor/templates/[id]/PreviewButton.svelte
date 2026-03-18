<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { API } from '$lib/services/api.svelte';
	import { type TemplatePreviewRequest, type TemplatePreviewResponse } from '$lib/api_types';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { m } from '$lib/paraglide/messages';
	import { base } from '$app/paths';

	let {
		courseId,
		form
	}: {
		courseId: string;
		form: any;
	} = $props();

	let loading = $state(true);
	let open = $state(false);
	let data = $state<TemplatePreviewResponse | undefined>();
</script>

<Dialog.Root bind:open>
	<Dialog.Trigger>
		<Button
			onclick={() => {
				API.request<TemplatePreviewRequest, TemplatePreviewResponse>(
					`/api/v2/courses/${courseId}/templates/preview`,
					{
						method: 'POST',
						body: form.fields
					}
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
				{#each data.blocks as block, b_i}
					<h2 class="text-2xl">Blok {b_i + 1}:</h2>
					<div class="pl-4">
						{#each block.segments as segment, s_i}
							<h3 class="text-xl">Segment {s_i + 1}:</h3>
							<div class="pl-4">
								<p>
									<b>Požadovaný počet otázek: </b>
									{segment.reqQuestionCount}
								</p>
								<ul class="gap-4 pl-4">
									{#each segment.questionPool as qp}
										<li>
											<a target="_blank" href="{base}/app/1/tutor/questions/{qp.id}">
												({qp.id}) {qp.title}
											</a>
										</li>
									{/each}
								</ul>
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
