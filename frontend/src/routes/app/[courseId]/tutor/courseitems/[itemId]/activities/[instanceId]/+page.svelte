<script lang="ts">
	import { formatPoints } from '$lib/utils';
	import { goto } from '$app/navigation';
	import { API } from '$lib/services/api.svelte';
	import * as Form from '$lib/components/ui/form';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { TipTapDefaultContent } from '$lib/constants';
	import { m } from '$lib/paraglide/messages.js';
	import type { ActivityInstanceGetResponse, ActivityInstanceSaveResponse } from '$lib/api_types';
	import {
		ActivityInstanceSaveRequestSchema,
		type ActivityInstanceSaveRequest,
	} from '$lib/schemas';
	import TiptapRenderer from '$lib/components/tiptap-renderer/tiptap-renderer.svelte';

	let { data, params } = $props();

	$effect(() => {
		data.activityInstance.then((data) => setResult(data)).catch(() => {});
	});

	const defaultFormData: ActivityInstanceSaveRequest = {
		content: TipTapDefaultContent,
		points: 0,
		bonusPoints: 0,
		bonusPointsReason: '',
	};
	let form = $state(Form.createForm(ActivityInstanceSaveRequestSchema, defaultFormData));

	function setResult(res: ActivityInstanceGetResponse | ActivityInstanceSaveResponse) {
		form.fields = res.instanceData;
		if (!form.fields.points) {
			form.fields.points = 0;
		}
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(String(res.instanceData.id), {
			replaceState: true,
		});
	}

	async function handleSubmit(): Promise<void> {
		let request = API.request<ActivityInstanceSaveRequest, ActivityInstanceSaveResponse>(
			`/api/v2/courses/${params.courseId}/activities/instance/${params.instanceId}`,
			{
				method: 'PUT',
				body: form.fields,
			},
		);

		return request.then((res) => {
			setResult(res);
			toast.success(m.toast_success_saved());
		});
	}
</script>

{#await data.activityInstance}
	<Pageloader></Pageloader>
{:then staticResourceData}
	<div class="flex flex-row justify-between">
		<h1 class="mb-8 text-2xl">
			Activity:
			<b>
				{staticResourceData?.instanceData?.assignmentName}
			</b>
		</h1>
	</div>
	<Form.Root bind:form onsubmit={handleSubmit}>
		{#key form.fields}
			<div class="flex flex-col gap-4 p-2">
				<h3 class="text-2xl">{m.activity_instance_assignment()}</h3>
				{#if staticResourceData.instanceData.assignmentDescription}
					<TiptapRenderer
						jsonContent={staticResourceData.instanceData.assignmentDescription}
						courseId={params.courseId}
						filesToken={staticResourceData.instanceData.filesToken}
					></TiptapRenderer>
				{:else}
					{m.activity_instance_assignment_missing()}
				{/if}

				{#if staticResourceData.instanceData.assignmentExpectedResult}
					<h3 class="text-2xl">{m.activity_instance_expectation()}</h3>
					<TiptapRenderer
						jsonContent={staticResourceData.instanceData.assignmentExpectedResult}
						courseId={params.courseId}
						filesToken={staticResourceData.instanceData.filesToken}
					></TiptapRenderer>
				{/if}
				<h3 class="text-2xl">{m.activity_instance_submission()}</h3>
				<Form.Tiptap
					name="content"
					id="content"
					class="col-span-4"
					bind:value={form.fields.content}
					error={form.errors.content}
					courseId={params.courseId}
					enableFileLink
					enableFileUpload
					filesToken={staticResourceData?.instanceData.filesToken ?? ''}
				></Form.Tiptap>
				<div class="grid items-end gap-4 sm:grid-cols-4">
					<Form.TextInput
						title={m.activity_instance_points({
							min: formatPoints(staticResourceData.instanceData.pointsMin ?? 0),
							max: formatPoints(staticResourceData.instanceData.pointsMax ?? 0),
						})}
						id="pointsTotal"
						name="pointsTotal"
						innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl {staticResourceData
							.instanceData.pointsTotal >= staticResourceData.instanceData.pointsMin
							? 'text-green-500'
							: 'text-red-500'}"
						value={formatPoints(Number(form.fields.bonusPoints ?? 0) + Number(form.fields.points ?? 0))}
						disabled
						error=""
					></Form.TextInput>
					<Form.TextInput
						title={m.activity_instance_points({
							min: formatPoints(staticResourceData.instanceData.pointsMin ?? 0),
							max: formatPoints(staticResourceData.instanceData.pointsMax ?? 0),
						})}
						id="testPoints"
						name="testPoints"
						type="number"
						step="0.01"
						innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl {staticResourceData
							.instanceData.pointsTotal >= staticResourceData.instanceData.pointsMin
							? 'text-green-500'
							: 'text-red-500'}"
						bind:value={form.fields.points}
						error=""
					></Form.TextInput>
					<Form.TextInput
						title={m.testinstance_bonuspoints()}
						id="bonusPoints"
						name="bonusPoints"
						type="number"
						step="0.01"
						innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl"
						bind:value={form.fields.bonusPoints}
						error=""
					></Form.TextInput>
					<Form.TextInput
						title={m.testinstance_autobonuspoints()}
						id="autoBonusPoints"
						name="autoBonusPoints"
						innerClass="text-2xl sm:text-2xl md:text-2xl lg:text-2xl xl:text-2xl"
						value={formatPoints(staticResourceData.instanceData.autoBonusPoints)}
						disabled
						error=""
					></Form.TextInput>
					<Form.TextArea
						title={m.testinstance_bonuspoints_reason()}
						id="bonusPointsReason"
						name="bonusPointsReason"
						class="sm:col-span-4"
						bind:value={form.fields.bonusPointsReason!}
						error=""
					></Form.TextArea>
				</div>
			</div>
		{/key}
	</Form.Root>
{/await}
