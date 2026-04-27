<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import { page } from '$app/state';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import {
		type AnnouncementInsertRequest,
		type AnnouncementUpdateRequest,
		type AnnouncementGetByIdResponse,
		type AnnouncementInsertResponse,
		type AnnouncementUpdateResponse,
		type AnnouncementDTO
	} from '$lib/api_types';
	import { TipTapDefaultContent } from '$lib/constants';
	import { m } from '$lib/paraglide/messages';
	import { AnnouncementInsertRequestSchema } from '$lib/schemas';
	import { ColorOptions } from '$lib/components/ui/announcements/index.js';

	let { data } = $props();

	let isLoaded = $state(false);

	$effect(() => {
		if (data.ticket) {
			data.ticket
				.then((data) => setResult(data))
				.catch((err) => {
					console.error(err);
					toast.error('Failed to load announcement');
				});
		} else {
			form.fields = defaultFormData;
			isLoaded = true;
		}
	});

	const defaultFormData: AnnouncementDTO = {
		id: 0,
		version: 1,
		title: '',
		content: TipTapDefaultContent,
		color: 'red',
		active: true
	};
	let form = $state(Form.createForm(AnnouncementInsertRequestSchema, defaultFormData));

	function setResult(
		res: AnnouncementGetByIdResponse | AnnouncementInsertResponse | AnnouncementUpdateResponse
	): void {
		form.fields = res.data;
		isLoaded = true;
		goto(String(res.data.id), {
			replaceState: true
		});
	}

	async function handleSubmit(e: any) {
		let request;
		if (data.creating) {
			request = API.request<AnnouncementInsertRequest, AnnouncementInsertResponse>(
				`/api/v2/courses/${page.params.courseId}/announcements`,
				{
					method: 'POST',
					body: form.fields
				}
			);
		} else {
			request = API.request<AnnouncementUpdateRequest, AnnouncementUpdateResponse>(
				`/api/v2/courses/${page.params.courseId}/announcements/${page.params.id}`,
				{
					method: 'PUT',
					body: form.fields
				}
			);
		}

		await request
			.then((res) => {
				setResult(res);
				toast.success(m.toast_success_saved());
			})
			.catch(() => {});
	}
</script>

{#await data.ticket}
	<Pageloader></Pageloader>
{:then staticResourceData}
	{#if isLoaded}
		<div class="flex flex-row justify-between">
			<h1 class="mb-8 text-2xl">
				Announcement:
				<b>
					{staticResourceData?.data?.title ?? 'New announcement'}
				</b>
			</h1>
		</div>
		<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating}>
			<div class="grid grid-cols-12 gap-4">
				<Form.TextInput
					title={m.announcement_title()}
					name="title"
					id="title"
					type="text"
					class="col-span-12 sm:col-span-8"
					bind:value={form.fields.title}
					error={form.errors.title}
				></Form.TextInput>
				<Form.SingleSelect
					title={m.announcement_color()}
					name="color"
					id="color"
					class="col-span-12 sm:col-span-2"
					bind:value={form.fields.color}
					options={ColorOptions}
					error={form.errors.color}
				></Form.SingleSelect>
				<Form.Checkbox
					title={m.announcement_active()}
					name="active"
					id="active"
					class="col-span-12 sm:col-span-2"
					wide
					bind:value={form.fields.active}
					error={form.errors.active}
				></Form.Checkbox>
				<Form.Tiptap
					title={m.announcement_content()}
					name="content"
					id="content"
					class="col-span-12"
					bind:value={form.fields.content}
					error={form.errors.content}
					enableFileUpload
					enableFileLink
					courseId={page.params.courseId}
					filesToken={staticResourceData?.data.filesToken ?? ''}
				></Form.Tiptap>
			</div>
		</Form.Root>
	{/if}
{/await}
