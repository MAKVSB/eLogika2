<script lang="ts">
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';
	import * as Alert from '$lib/components/ui/alert/index.js';
	import type { CourseAnnouncementDTO } from '$lib/api_types';
	import TiptapRenderer from '../../tiptap-renderer/tiptap-renderer.svelte';
	import { localStore } from '$lib/localstore.svelte';

	let closedAnnouncements = localStore<
		{
			userId: number;
			courseId: number;
			updatedAt: string;
			announcementId: number;
		}[]
	>('closed_announcements', []);

	let {
		announcements,
		courseId,
		userId,
	}: {
		courseId: number;
		announcements: CourseAnnouncementDTO[];
		userId: number;
	} = $props();

	function isHidden(a: CourseAnnouncementDTO) {
		return closedAnnouncements.value.find((v) => {
			return (
				courseId == v.courseId &&
				a.id == v.announcementId &&
				v.updatedAt == String(a.updatedAt) &&
				v.userId == userId
			);
		});
	}

	function hide(a: CourseAnnouncementDTO) {
		closedAnnouncements.value.push({
			courseId: courseId,
			updatedAt: String(a.updatedAt),
			announcementId: a.id,
			userId: userId,
		});
	}
</script>

{#snippet announcement(a: CourseAnnouncementDTO)}
	{#if !isHidden(a)}
		<Alert.Root
			variant={a.color as 'default' | 'destructive' | 'red' | 'yellow' | 'green' | 'blue'}
			class="mb-4"
		>
			<CircleAlertIcon class="size-4" />
			<Alert.Title>{a.title}</Alert.Title>
			{#if a.content}
				<Alert.Description>
					<TiptapRenderer jsonContent={a.content} {courseId} filesToken={a.filesToken}
					></TiptapRenderer>
				</Alert.Description>
			{/if}

			<button
				class="ring-offset-background focus:ring-ring [&amp;_svg:not([class*='size-'])]:size-4 [&amp;_svg]:pointer-events-none [&amp;_svg]:shrink-0 absolute end-4 top-4 rounded-xs opacity-70 transition-opacity hover:opacity-100 focus:ring-2 focus:ring-offset-2 focus:outline-hidden disabled:pointer-events-none"
				id="bits-c4038"
				data-dialog-close=""
				tabindex="0"
				data-state="open"
				onclick={() => {
					hide(a);
				}}
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					width="24"
					height="24"
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="2"
					stroke-linecap="round"
					stroke-linejoin="round"
					class="lucide-icon lucide lucide-x"
				>
					<path d="M18 6 6 18"></path>
					<path d="m6 6 12 12"></path>
				</svg>
				<span class="sr-only">Close</span>
			</button>
		</Alert.Root>
	{/if}
{/snippet}

{#each announcements as a (a.id)}
	{@render announcement(a)}
{/each}
