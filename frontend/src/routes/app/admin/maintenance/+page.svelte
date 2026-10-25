<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import { type EmailInsertResponse } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { type EmailInsertRequest } from '$lib/schemas';
	import { toast } from 'svelte-sonner';
	import Button from '$lib/components/ui/button/button.svelte';
	import { ParaglideMessage } from '@inlang/paraglide-js-svelte';

	async function callUpdate(): Promise<void> {
		const request = API.request<EmailInsertRequest, EmailInsertResponse>(
			`/api/v2/maintenance/update`,
			{
				method: 'POST',
			},
		);
		return request.then(() => {
			toast.success(m.toast_success_update());
		});
	}
</script>

<div class="flex flex-row justify-between">
	<h1 class="mb-8 text-2xl">
		{m.menu_tutor_maintenance()}
	</h1>
</div>
<div class="flex flex-col gap-4">
	<div class="bg-muted space-y-4 rounded-lg border p-4">
		<h2 class="text-lg font-semibold">{m.maintenance_update_title()}</h2>

		<p class="text-muted-foreground text-sm">
			<ParaglideMessage message={m.maintenance_update_desc}>
				{#snippet b({ children })}
					<strong>
						{@render children?.()}
					</strong>
				{/snippet}
			</ParaglideMessage>
		</p>

		<div
			class="flex gap-3 border-l-4 border-red-500 bg-red-50 p-3 dark:border-red-900 dark:bg-red-950"
		>
			<svg
				class="h-5 w-5 text-red-500 dark:text-red-400"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
				/>
			</svg>
			<div class="text-sm text-red-800 dark:text-red-200">
				<strong>
					{m.maintenance_update_warning()}
				</strong>
				<ParaglideMessage message={m.maintenance_update_warning_message}>
					{#snippet b({ children })}
						<strong>
							{@render children?.()}
						</strong>
					{/snippet}
				</ParaglideMessage>
			</div>
		</div>

		<div class="pt-2">
			<Button variant="destructive" onclick={callUpdate}>{m.maintenance_update_button()}</Button>
		</div>
	</div>
</div>
