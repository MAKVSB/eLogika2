<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { API } from '$lib/services/api.svelte';
	import * as Form from '$lib/components/ui/form';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { TipTapDefaultContent } from '$lib/constants';
	import { m } from '$lib/paraglide/messages.js';
	import {
		FileIntentEnum,
		type ActivityInstanceGetResponse,
		type ActivityInstanceSaveResponse,
		type TestInstancePrepareRequest,
		type TestInstancePrepareResponse,
	} from '$lib/api_types';
	import {
		ActivityInstanceSaveRequestSchema,
		type ActivityInstanceSaveRequest,
	} from '$lib/schemas';
	import TiptapRenderer from '$lib/components/tiptap-renderer/tiptap-renderer.svelte';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';

	let { data, params } = $props();
	let courseId = $derived<string | null>(params.courseId);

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
		if (res.instanceData.id != 0) {
			goto(
				resolve('/app/[courseId]/student/activities/[courseItemId]/[instanceId]', {
					...params,
					instanceId: String(res.instanceData.id),
				}),
				{
					replaceState: true,
				},
			);
		}
	}

	async function handleSubmit(): Promise<void> {
		let instanceData = 0;

		if (params.instanceId == '0') {
			const newInstanceData = await API.request<
				TestInstancePrepareRequest,
				TestInstancePrepareResponse
			>(`/api/v2/courses/${courseId}/activities/prepare`, {
				method: 'PUT',
				body: {
					termId: Number(page.url.searchParams.get('termId')),
					courseItemId: Number(params.courseItemId),
				},
			});
			if (newInstanceData) {
				instanceData = newInstanceData.instanceId;
			} else {
				return;
			}
		} else {
			instanceData = Number(params.instanceId);
		}

		API.request<ActivityInstanceSaveRequest, ActivityInstanceSaveResponse>(
			`/api/v2/courses/${params.courseId}/activities/instance/${instanceData}`,
			{
				method: 'PUT',
				body: {
					...form.fields,
				},
			},
		).then((res) => {
			setResult(res);
			toast.success(m.toast_success_saved());
		});
	}
</script>

{#snippet saveButtons()}
	<Form.Button
		class="w-30"
		isSubmitting={form.isSubmitting}
		text={params.instanceId == '0' ? m.activity_submit() : m.save()}
		textSubmiting={params.instanceId == '0' ? m.activity_submit_progress() : m.save_progress()}
	></Form.Button>
{/snippet}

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
	<Form.Root
		bind:form
		onsubmit={handleSubmit}
		additionalButtons={saveButtons}
		hideDefaultbutton={true}
	>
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
					disabled={!staticResourceData.instanceData.editable}
					enableFileUpload
					enableFileLink
					courseId={params.courseId}
					fileUploadIntent={FileIntentEnum.ACTIVITYRESULT}
					fileUploadResourceId={staticResourceData.instanceData.id}
					fileUploadCourseItemId={params.courseItemId}
					filesToken={staticResourceData.instanceData.filesToken}
				></Form.Tiptap>
			</div>
		{/key}
	</Form.Root>
{/await}
