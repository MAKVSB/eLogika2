<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import {
		QuestionTypeEnum,
		QuestionFormatEnum,
		type QuestionCheckedByDTO,
		type QuestionCheckResponse,
		type QuestionGetByIdResponse,
		type QuestionInsertResponse,
		type QuestionUpdateResponse,
		type QuestionInsertRequest,
		type QuestionUpdateRequest,
		type QuestionVersionDTO,
	} from '$lib/api_types';
	import { Button } from '$lib/components/ui/button';
	import GlobalState from '$lib/shared.svelte';
	import { TipTapDefaultContent } from '$lib/constants';
	import { m } from '$lib/paraglide/messages';
	import * as Tabs from '$lib/components/ui/tabs/index.js';
	import TabAnswer from './TabAnswer.svelte';
	import TabSteps from './TabSteps.svelte';
	import TabQuestion from './TabQuestion.svelte';
	import { QuestionUpdateRequestSchema } from '$lib/schemas';
	import { displayUserName } from '$lib/utils';
	import TabPreview from './TabPreview.svelte';
	import TabVersions from './TabVersions/TabVersions.svelte';

	let { data, params } = $props();

	let isLoaded = $state(false);
	let toNewQuestion = $state(false);

	$effect(() => {
		if (data.question) {
			data.question
				.then((data) => setResult(data))
				.catch((err) => {
					console.error(err);
					toast.error('Failed to load question');
				});
		} else {
			form.fields = defaultFormData;
			isLoaded = true;
		}
	});

	let versions: QuestionVersionDTO[] = $state([]);
	let isArchiveVersion: boolean = $state(false);
	let checkedBy = $state<QuestionCheckedByDTO[]>([]);

	const defaultFormData: QuestionUpdateRequest = {
		title: '',
		content: TipTapDefaultContent,
		timeToRead: 30,
		timeToProcess: 30,
		questionType: QuestionTypeEnum.EXAM,
		questionFormat: QuestionFormatEnum.ABCD,
		includeAnswerSpace: false,
		active: true,
		chapterId: 0,
		categoryId: 0,
		steps: [],
		answers: [],
		version: 1,
		asNewVersion: false,
	};
	let form = $state(Form.createForm(QuestionUpdateRequestSchema, defaultFormData));

	function setResult(
		res: QuestionGetByIdResponse | QuestionInsertResponse | QuestionUpdateResponse,
	) {
		if (toNewQuestion) {
			window.location.reload();
		}

		form.fields = {
			...res.data,
			asNewVersion: false,
		};
		versions = res.data.versions;
		isArchiveVersion = res.data.isArchiveVersion;
		checkedBy = res.data.checkedBy;
		isLoaded = true;

		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(String(res.data.id), {
			replaceState: true,
		});
	}

	async function handleSubmit(e: SubmitEvent) {
		let request;
		if (data.creating) {
			request = API.request<QuestionInsertRequest, QuestionInsertResponse>(
				`/api/v2/courses/${params.courseId}/questions`,
				{
					method: 'POST',
					body: form.fields,
				},
			);
		} else {
			if (!e.submitter?.dataset.newVersion) {
				if (!window.confirm(m.warning_question_may_be_used())) {
					return;
				}
			}
			request = API.request<QuestionUpdateRequest, QuestionUpdateResponse>(
				`/api/v2/courses/${params.courseId}/questions/${params.id}`,
				{
					method: 'PUT',
					body: {
						...form.fields,
						asNewVersion: e.submitter?.dataset.newVersion ? true : false,
					},
				},
			);
		}

		await request
			.then((res) => {
				setResult(res);
				toast.success(m.toast_success_saved());
			})
			.catch(() => {});
	}

	async function toggleCheck(check: boolean) {
		if (!data.creating) {
			await API.request<null, QuestionCheckResponse>(
				`api/v2/courses/${params.courseId}/questions/${params.id}/check`,
				{
					method: check ? 'POST' : 'DELETE',
				},
			)
				.then((res) => {
					checkedBy = res.checkedBy;
					toast.success(m.toast_success_saved());
				})
				.catch(() => {});
		}
	}

	function printUserName(user: QuestionCheckedByDTO, last: boolean) {
		return displayUserName(user) + `${last ? '' : ', '}`;
	}
</script>

{#snippet additionalButtons()}
	<Form.Button
		text={data.creating ? m.create() : m.question_btn_save_newversion()}
		textSubmiting={data.creating ? m.create_progress() : m.save_progress()}
		data-new-version
		isSubmitting={form.isSubmitting}
	></Form.Button>
	{#if data.creating}
		<Form.Button
			text={data.creating ? m.create_and_next() : m.question_btn_save_newversion()}
			textSubmiting={data.creating ? m.create_progress() : m.save_progress()}
			data-new-version
			isSubmitting={form.isSubmitting}
			onclick={() => {
				toNewQuestion = true;
			}}
		></Form.Button>
	{:else}
		<Form.Button
			isSubmitting={form.isSubmitting}
			text={m.question_btn_save()}
			textSubmiting={m.save_progress()}
		></Form.Button>
		{#if checkedBy.find((user: QuestionCheckedByDTO) => user.id == GlobalState.loggedUser?.id)}
			<Button variant="destructive" onclick={() => toggleCheck(false)}
				>{m.question_check_action_uncheck()}</Button
			>
		{:else}
			<Button variant="outline" onclick={() => toggleCheck(true)} class="bg-green-500">
				{m.question_check_action_check()}
			</Button>
		{/if}
	{/if}
{/snippet}

{#await data.question}
	<Pageloader></Pageloader>
{:then staticResourceData}
	{#if isLoaded}
		<div class="flex flex-row justify-between">
			<h1 class="mb-8 text-2xl">
				{m.management_questions({ single: 'true' })}:
				<b>
					{staticResourceData?.data?.title ?? m.management_questions_new()}
				</b>
			</h1>
		</div>
		{#if isArchiveVersion}
			<div class="dark:bg-red-90 w-full rounded-xl bg-red-500 p-4">
				{m.question_warning_archive_version()}
			</div>
		{/if}
		<Form.Root
			bind:form
			onsubmit={handleSubmit}
			isCreating={data.creating}
			{additionalButtons}
			hideDefaultbutton
		>
			<Tabs.Root value="question" class="mb-8">
				<Tabs.List>
					<Tabs.Trigger value="question">{m.question_tab_main()}</Tabs.Trigger>
					<Tabs.Trigger value="answers">{m.question_tab_answers()}</Tabs.Trigger>
					<Tabs.Trigger value="steps">{m.question_tab_steps()}</Tabs.Trigger>
					<Tabs.Trigger value="versions">{m.question_tab_versions()}</Tabs.Trigger>
					<Tabs.Trigger value="preview">{m.question_tab_preview()}</Tabs.Trigger>
				</Tabs.List>
				<Tabs.Content value="question">
					<TabQuestion bind:form courseId={params.courseId}></TabQuestion>
				</Tabs.Content>
				<Tabs.Content value="answers">
					<TabAnswer
						bind:form
						courseId={params.courseId}
						filesToken={staticResourceData?.data.filesToken ?? ''}
					></TabAnswer>
				</Tabs.Content>
				<Tabs.Content value="steps">
					<TabSteps bind:form courseId={params.courseId}></TabSteps>
				</Tabs.Content>
				<Tabs.Content value="versions">
					<TabVersions bind:versions bind:isArchiveVersion></TabVersions>
				</Tabs.Content>
				<Tabs.Content value="preview">
					<TabPreview
						question={form.fields}
						courseId={params.courseId}
						filesToken={staticResourceData?.data.filesToken ?? ''}
					></TabPreview>
				</Tabs.Content>
				<Tabs.List direction="up">
					<Tabs.Trigger direction="up" value="question">{m.question_tab_main()}</Tabs.Trigger>
					<Tabs.Trigger direction="up" value="answers">{m.question_tab_answers()}</Tabs.Trigger>
					<Tabs.Trigger direction="up" value="steps">{m.question_tab_steps()}</Tabs.Trigger>
					<Tabs.Trigger direction="up" value="versions">{m.question_tab_versions()}</Tabs.Trigger>
					<Tabs.Trigger direction="up" value="preview">{m.question_tab_preview()}</Tabs.Trigger>
				</Tabs.List>
			</Tabs.Root>
		</Form.Root>

		<div class="flex flex-col gap-8 p-2">
			{#if staticResourceData?.data.id}
				<div class="my-4 flex grow gap-4 rounded-md border p-4">
					{m.question_check_checkedby()}:
					{#each checkedBy as user, index (user.id)}
						{printUserName(user, staticResourceData?.data.checkedBy.length - 1 == index)}
					{/each}
				</div>
			{/if}
		</div>
	{/if}
{/await}
