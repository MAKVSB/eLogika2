<script lang="ts">
	import { TermsLeaveMultiRequestSchema } from '$lib/schemas';
	import * as Form from '$lib/components/ui/form';
	import {
		TermLeaveMultiModeEnum,
		type TermsLeaveMultiRequest,
		type TermsLeaveMultiResponse,
	} from '$lib/api_types';
	import { enumToOptions } from '$lib/utils';
	import { API } from '$lib/services/api.svelte';
	import { toast } from 'svelte-sonner';
	import { m } from '$lib/paraglide/messages';
	import { invalidate } from '$app/navigation';

	let {
		courseId,
		itemId,
		termId,
	}: {
		courseId: string;
		itemId: string;
		termId: string;
	} = $props();

	const defaultFormData: TermsLeaveMultiRequest = {
		mode: TermLeaveMultiModeEnum.REQUIREMENTS_NOT_MET,
		points: 0,
	};
	let form = $state(Form.createForm(TermsLeaveMultiRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<void> {
		let request = API.request<TermsLeaveMultiRequest, TermsLeaveMultiResponse>(
			`/api/v2/courses/${courseId}/items/${itemId}/terms/${termId}/students/multi`,
			{
				method: 'DELETE',
				body: {
					...form.fields,
				},
			},
		);

		return request.then(() => {
			toast.success(m.toast_success_term_signout());
			invalidate((url) => {
				return (
					url.pathname == `/api/v2/courses/${courseId}/items/${itemId}/terms/${termId}/students`
				);
			});
		});
	}
</script>

<Form.Root
	onsubmit={handleSubmit}
	hideDefaultbutton
	bind:form
	class="flex flex-row items-center justify-end"
>
	{m.term_signout_multi_header()}
	<Form.SingleSelect
		title=""
		name="signoutMultiMode"
		id="signoutMultiMode"
		options={enumToOptions(TermLeaveMultiModeEnum, m.term_leave_multi_mode_enum)}
		bind:value={form.fields.mode}
		error={form.errors.mode}
	></Form.SingleSelect>
	{#if form.fields.mode == TermLeaveMultiModeEnum.POINTS_BELOW}
		<Form.TextInput
			title=""
			name="signoutMultiPoints"
			id="signoutMultiPoints"
			type="number"
			step="0.01"
			bind:value={form.fields.points}
			error={form.errors.points}
		></Form.TextInput>
		{m.term_signout_multi_points()}
	{/if}
	<Form.Button
		text={m.term_signout_multi()}
		isSubmitting={form.isSubmitting}
		textSubmiting={m.term_signout_running()}
	></Form.Button>
</Form.Root>
