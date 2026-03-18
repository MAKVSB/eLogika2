<script lang="ts">
	import GlobalState from '$lib/shared.svelte.js';
	import { EmailInsertRequestSchema } from '$lib/schemas';
	import * as Form from '$lib/components/ui/form';
	import * as Table from '$lib/components/ui/table';
	import { m } from '$lib/paraglide/messages';
	import { Button } from '$lib/components/ui/button';
	import AddRecipientModal from './AddRecipientModal.svelte';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import {
		type EmailGetRecipientsRequest,
		type EmailGetRecipientsResponse,
		type EmailRecipientDTO,
		type EmailRetryResponse
	} from '$lib/api_types';
	import { API } from '$lib/services/api.svelte';
	import { toast } from 'svelte-sonner';
	import Recipient from './Recipient.svelte';

	let {
		form = $bindable(),
		courseId,
		messageId
	}: {
		form: Form.FormData<typeof EmailInsertRequestSchema>;
		courseId: number;
		messageId?: number;
	} = $props();

	let isModalOpen = $state(false);

	function addRecipients(recipients: EmailRecipientDTO[]): boolean {
		recipients.forEach((recipient) => {
			const foundSame = form.fields.recipients?.find((f) => f.recipientId == recipient.recipientId);
			if (!foundSame) {
				form.fields.recipients?.push(recipient);
			}
		});
		return true;
	}

	enum EntityTypeEnum {
		USER = 'USER',
		CLASS = 'CLASS',
		COURSE = 'COURSE'
	}
	async function fetchRecipientsData(
		entityType: EntityTypeEnum,
		courseId?: number,
		classId?: number,
		userLogin?: string
	): Promise<EmailRecipientDTO[]> {
		let body: EmailGetRecipientsRequest = {};
		switch (entityType) {
			case EntityTypeEnum.COURSE:
				body.courseId = courseId as number;
				break;
			case EntityTypeEnum.CLASS:
				body.classId = classId as number;
				break;
			case EntityTypeEnum.USER:
				body.userLogin = userLogin as string;
				break;
			default:
				return [];
		}

		return await API.request<EmailGetRecipientsRequest, EmailGetRecipientsResponse>(
			'/api/v2/emails/' + courseId + '/recipients',
			{
				method: 'POST',
				body
			}
		)
			.then((res) => {
				return res.recipients;
			})
			.catch(() => {
				return [];
			});
	}

	function getSearchParamOrDefault<T>(
		paramName: string,
		defaulVal: T,
		convertFunc?: (s: string) => T
	): T {
		const val = page.url.searchParams.get(paramName);
		if (val == null) {
			return defaulVal;
		}
		if (convertFunc) {
			return convertFunc(val);
		}
		return val as unknown as T;
	}

	onMount(() => {
		const defaultType = page.url.searchParams.get('email_default_type');
		if (defaultType) {
			const cId = getSearchParamOrDefault('email_default_course', courseId, Number);
			const sId = getSearchParamOrDefault('email_default_class', 0, Number);
			const login = getSearchParamOrDefault('email_default_login', '', String);

			fetchRecipientsData(defaultType as EntityTypeEnum, cId, sId, login).then((res) => {
				addRecipients(res);
			});
		}
	});
</script>

<Button
	onclick={() => {
		isModalOpen = true;
	}}>{m.email_recipient_add()}</Button
>

{#if isModalOpen}
	<AddRecipientModal
		bind:isOpen={isModalOpen}
		{courseId}
		role={GlobalState.activeRole}
		{addRecipients}
		recipientFetchFunc={fetchRecipientsData}
	></AddRecipientModal>
{/if}

<Table.Root>
	<Table.Header>
		<Table.Row>
			<Table.Cell>{m.email_recipient()}</Table.Cell>
			<Table.Cell class="text-center">
				{m.email_status()}
				<br />
				{m.email_last_try()}
			</Table.Cell>
			<Table.Cell class="text-right">{m.actions()}</Table.Cell>
		</Table.Row>
	</Table.Header>
	<Table.Body>
		{#each form.fields.recipients as recipient, rec_id}
			<Recipient
				{courseId}
				{messageId}
				bind:recipient={form.fields.recipients[rec_id] as never as EmailRecipientDTO}
				del={() => {
					if (form.fields.recipients) {
						form.fields.recipients = form.fields.recipients?.filter(
							(f) => !(f.id == recipient.id && f.recipientId == recipient.recipientId)
						);
					}
				}}
			></Recipient>
		{/each}
	</Table.Body>
</Table.Root>
