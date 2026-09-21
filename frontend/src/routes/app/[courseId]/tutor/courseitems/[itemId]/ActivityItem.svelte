<script lang="ts">
	import * as Form from '$lib/components/ui/form';
	import { m } from '$lib/paraglide/messages';

	let {
		fields = $bindable(),
		errors,
		disabled,
		courseId,
		filesToken,
	}: {
		fields: any;
		errors?: any;
		disabled?: boolean;
		courseId: string;
		filesToken: string;
	} = $props();
</script>

<div class="flex flex-col gap-4">
	{#key fields}
		<Form.Tiptap
			title={m.courseitem_group_activity_assignment()}
			name="description"
			id="description"
			bind:value={fields.description}
			error={errors.description}
			{disabled}
			enableFileUpload
			enableFileLink
			{courseId}
			{filesToken}
		></Form.Tiptap>
		<Form.Tiptap
			title={m.courseitem_group_activity_expectedresult()}
			name="expectedResult"
			id="expectedResult"
			bind:value={fields.expectedResult}
			error={errors.expectedResult}
			{disabled}
			enableFileUpload
			enableFileLink
			{courseId}
			{filesToken}
		></Form.Tiptap>
	{/key}
</div>
