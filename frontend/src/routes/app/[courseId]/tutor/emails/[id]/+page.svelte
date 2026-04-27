<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import { page } from '$app/state';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import {
		type EmailGetByIdResponse,
		type EmailMessageDTO,
		type EmailInsertResponse,
		type EmailUpdateRequest,
		type EmailUpdateResponse
	} from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { EmailInsertRequestSchema, type EmailInsertRequest } from '$lib/schemas';
	import { toast } from 'svelte-sonner';
	import DateField from '$lib/components/ui/date-field/date-field.svelte';
	import { Label } from '$lib/components/ui/label';
	import {
		getLocalTimeZone,
		now,
		parseAbsoluteToLocal,
		ZonedDateTime
	} from '@internationalized/date';
	import { getLocale } from '$lib/paraglide/runtime';
	import Recipients from '$lib/components/email/Recipients.svelte';

	let locale = getLocale();

	let courseId = $derived<string | null>(page.params.courseId);
	let { data } = $props();

	$effect(() => {
		if (data.template) {
			data.template.then((data) => setResult(data)).catch(() => {});
		} else {
			form.fields = defaultFormData;
		}
	});

	let helperFieldScheduledFor: ZonedDateTime = $state(now(getLocalTimeZone()).add({ minutes: 5 }));

	const defaultFormData: Omit<EmailMessageDTO, 'sender' | 'createdAt'> = {
		id: 0,
		subject: '',
		body: '',
		scheduledFor: now(getLocalTimeZone()).add({ minutes: 5 }).toAbsoluteString(),
		recipients: []
	};
	let form = $state(Form.createForm(EmailInsertRequestSchema, defaultFormData));

	function setResult(res: EmailGetByIdResponse | EmailInsertResponse | EmailUpdateResponse) {
		form.fields = res.data;
		helperFieldScheduledFor = parseAbsoluteToLocal(res.data.scheduledFor);
		goto(String(res.data.id), {
			replaceState: true
		});
		isDisabled = res.data.id != 0 && new Date(res.data.scheduledFor).getTime() < Date.now();
	}

	function helperFieldChanged() {
		if (helperFieldScheduledFor) {
			form.fields.scheduledFor = helperFieldScheduledFor?.toAbsoluteString();
		} else {
			form.fields.scheduledFor = '';
		}
	}

	async function handleSubmit(): Promise<any> {
		let request;
		if (data.creating) {
			request = API.request<EmailInsertRequest, EmailInsertResponse>(`/api/v2/emails/${courseId}`, {
				method: 'POST',
				body: form.fields
			});
		} else {
			request = API.request<EmailUpdateRequest, EmailUpdateResponse>(
				`/api/v2/emails/${courseId}/${page.params.id}`,
				{
					method: 'PUT',
					body: form.fields
				}
			);
		}
		return request.then((res) => {
			setResult(res);
			if (data.creating) {
				toast.success(m.toast_success_created());
			} else {
				toast.success(m.toast_success_saved());
			}
		});
	}

	let isDisabled = $state(false);
</script>

{#await data.template}
	<Pageloader></Pageloader>
{:then staticResourceData}
	<div class="flex flex-row justify-between">
		<h1 class="mb-8 text-2xl">
			Email:
			<b>
				{staticResourceData?.data?.subject ?? 'New email'}
			</b>
		</h1>
	</div>
	<div class="my-4 grid grid-cols-12 gap-4 p-2">
		<div class="col-span-12 flex flex-col gap-4 lg:col-span-8">
			<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating}>
				<Form.TextInput
					title={m.email_subject()}
					name="subject"
					id="subject"
					type="text"
					bind:value={form.fields.subject}
					error={form.errors.subject}
					disabled={isDisabled}
				></Form.TextInput>
				<Form.TextArea
					title={m.email_body()}
					name="body"
					id="body"
					class="col-span-6 sm:col-span-3"
					bind:value={form.fields.body}
					error={form.errors.body}
					disabled={isDisabled}
				></Form.TextArea>
				<div class="flex flex-col gap-2">
					<Label for="active">{m.email_scheduled_for()}</Label>
					<DateField
						id="scheduledFor"
						name="scheduledFor"
						bind:value={helperFieldScheduledFor}
						{locale}
						granularity="minute"
						onValueChange={helperFieldChanged}
						disabled={isDisabled}
					></DateField>
					{#if form.errors.scheduledFor}
						<p class="text-sm text-red-500">{form.errors.scheduledFor}</p>
					{/if}
				</div>
			</Form.Root>
		</div>
		<div class="bg-blue col-span-12 flex flex-col gap-4 lg:col-span-4">
			<h2 class="text-xl">{m.email_recipients()}</h2>
			<Recipients
				bind:form
				courseId={Number(page.params.courseId)}
				messageId={Number(page.params.id)}
			></Recipients>
		</div>
	</div>
{/await}
