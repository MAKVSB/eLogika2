<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import { displayUserName } from '$lib/utils';
	import { m } from '$lib/paraglide/messages';
	import { Button } from '$lib/components/ui/button';
	import {
		EmailQueueStatusEnum,
		type EmailRecipientDTO,
		type EmailRetryResponse,
	} from '$lib/api_types';
	import { API } from '$lib/services/api.svelte';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { getLocale } from '$lib/paraglide/runtime';
	import { toast } from 'svelte-sonner';

	let {
		courseId,
		messageId,
		recipient = $bindable(),
		del,
	}: {
		courseId: number;
		messageId?: number;
		recipient: EmailRecipientDTO;
		del: () => void;
	} = $props();

	let isSubmitting = $state(false);

	async function retry(recip: EmailRecipientDTO) {
		isSubmitting = true;
		await API.request<null, EmailRetryResponse>(
			'/api/v2/emails/' + courseId + '/' + messageId + '/retry/' + recip.id,
			{
				method: 'POST',
			},
		)
			.then((res) => {
				recipient = res.data;
			})
			.catch(() => {
				toast.error('Failed to reschedule email');
			})
			.finally(() => {
				isSubmitting = false;
			});
	}
</script>

<Table.Row>
	<Table.Cell>
		<p>
			{displayUserName(recipient.recipient)}
			<br />
			{recipient.recipient.email}
		</p>
	</Table.Cell>
	<Table.Cell>
		<Tooltip.Provider>
			<Tooltip.Root>
				<Tooltip.Trigger class="w-full text-center">
					{m.email_status_enum({ value: recipient.status })} <br />
					{#if recipient.lastSendAttempt}
						{new Date(recipient.lastSendAttempt).toLocaleString(getLocale())}
					{/if}
				</Tooltip.Trigger>
				<Tooltip.Content class="flex max-w-60 flex-col">
					{#each recipient.eventLog as event (event.time)}
						<p><b>{new Date(event.time).toLocaleString(getLocale())}: </b>{event.message}</p>
					{:else}
						{m.email_no_events()}
					{/each}
				</Tooltip.Content>
			</Tooltip.Root>
		</Tooltip.Provider>
	</Table.Cell>
	<Table.Cell>
		{#if recipient.id == 0}
			<Button variant="destructive" onclick={del}>
				{m.remove()}
			</Button>
		{:else if recipient.status == EmailQueueStatusEnum.FAILED && messageId != 0}
			<Button
				onclick={() => {
					retry(recipient);
				}}
				disabled={isSubmitting}
			>
				{m.emails_recipient_retry()}
			</Button>
		{/if}
	</Table.Cell>
</Table.Row>
