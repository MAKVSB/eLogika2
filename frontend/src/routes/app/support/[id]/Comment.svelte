<script lang="ts">
	import { type SupportTicketCommentDTO } from '$lib/api_types';
	import TiptapRenderer from '$lib/components/tiptap-renderer/tiptap-renderer.svelte';
	import { m } from '$lib/paraglide/messages';
	import { displayUserName, formatDateTime } from '$lib/utils';
	import { getLocale } from '$lib/paraglide/runtime';

	let {
		comment,
		filesToken,
	}: {
		comment: SupportTicketCommentDTO;
		filesToken: string;
	} = $props();
</script>

{#if comment.content}
	<div class="flex flex-col gap-4 border-2 p-4">
		{m.ticket_comment_sentby({
			userString: displayUserName(comment.createdBy),
			createdAt: formatDateTime(comment.createdAt, getLocale(), {
				dateStyle: 'short',
				timeStyle: 'short',
			}),
		})}:
		<TiptapRenderer jsonContent={comment.content} courseId={0} {filesToken}></TiptapRenderer>
	</div>
{/if}
