<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button/index.js';
	import { m } from '$lib/paraglide/messages';
	import { API } from '$lib/services/api.svelte';
	import type { TermsJoinRequest, TermsJoinResponse } from '$lib/api_types';
	import { invalidateAll } from '$app/navigation';

	let {
		userId,
		isJoined,
	}: {
		userId: number | string;
		isJoined: boolean;
	} = $props();

	async function termSignOut() {
		await API.request<TermsJoinRequest, TermsJoinResponse>(
			`/api/v2/courses/${page.params.courseId}/items/${page.params.itemId}/terms/${page.params.termId}/students`,
			{
				method: 'DELETE',
				body: {
					userId: Number(userId),
				},
			},
		)
			.then(() => {
				invalidateAll();
			})
			.catch(() => {});
	}
</script>

<div class="flex justify-between gap-2">
	<Button variant="outline" class="relative" onclick={() => termSignOut()} disabled={!isJoined}>
		<span>{m.term_signout_student()}</span>
	</Button>
</div>
