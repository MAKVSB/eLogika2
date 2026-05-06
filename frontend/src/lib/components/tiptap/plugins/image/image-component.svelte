<script lang="ts">
	import Button from '$lib/components/ui/button/button.svelte';
	import Input from '$lib/components/ui/input/input.svelte';
	import { Label } from '$lib/components/ui/label';
	import { m } from '$lib/paraglide/messages';
	import { API } from '$lib/services/api.svelte';
	import { resize, type ResizeDetail } from '@svelte-put/resize';
	import type { NodeViewProps } from '@tiptap/core';
	import { toast } from 'svelte-sonner';
	import { NodeViewWrapper } from 'svelte-tiptap';

	let { node, updateAttributes, selected, deleteNode, editor, extension }: NodeViewProps = $props();

	const updateSrc = (e: Event & { currentTarget?: EventTarget & HTMLInputElement }) => {
		updateAttributes({ src: e.currentTarget.value });
	};
	const updateLabel = (e: Event & { currentTarget?: EventTarget & HTMLInputElement }) => {
		updateAttributes({ label: e.currentTarget.value });
	};

	async function downloadFile() {
		try {
			let url = node.attrs.src as string;
			if (node.attrs.mode === 'storage') {
				url = `${import.meta.env.VITE_API_URL}/api/v2/courses/0/files/${node.attrs.src}`;
			}

			await API.request<any, Blob>(
				url,
				{
					method: 'GET',
					searchParams: {
						token: node.attrs.fileToken ?? extension.options.filesToken
					}
				},
				null,
				true
			);
		} catch (err) {
			console.error(err);
		}
	}

	function onResized(e: CustomEvent<ResizeDetail>) {
		updateAttributes({ width: e.detail.entry.borderBoxSize[0].inlineSize });
	}
</script>

<NodeViewWrapper class="my-4 w-full {selected && editor.options.editable ? 'border' : ''}">
	{#if selected && editor.options.editable}
		{#if (node.attrs.type as string).startsWith('image/')}
			{#if node.attrs.src}
				<div
					class="my-4 w-fit resize-x overflow-auto"
					use:resize
					onresized={onResized}
					style="width: {node.attrs.width}px"
				>
					<img
						src={node.attrs.mode === 'storage'
							? `${import.meta.env.VITE_API_URL}/api/v2/courses/0/files/${node.attrs.src}?token=${node.attrs.fileToken ?? extension.options.filesToken}`
							: node.attrs.src}
						alt={node.attrs.alt}
						class="my-4 w-full"
					/>
				</div>
			{:else}
				<span class="border border-red-500">No image</span>
			{/if}
		{:else}
			<div class="flex items-center gap-4 rounded-2xl p-4">
				{m.attachment()}:

				{#if node.attrs.label}
					{node.attrs.label} ({node.attrs.originalFilename})
				{:else}
					{node.attrs.originalFilename}
				{/if}
			</div>
		{/if}
		<div class="flex flex-col gap-4 p-4">
			<div class="grid grid-cols-2 gap-4">
				<div class="col-span-2">
					<Label>{m.attachment_source()}</Label>
					<Input value={node.attrs.src} disabled={node.attrs.mode != 'url'} onchange={updateSrc}
					></Input>
				</div>
			</div>
			<div class="grid grid-cols-2 gap-4">
				<div class="col-span-2">
					<Label>{m.attachment_label()}</Label>
					<Input value={node.attrs.label} oninput={updateLabel}></Input>
				</div>
			</div>
			<div class="flex flex-row gap-4">
				<Button variant="default" onclick={downloadFile}>{m.file_download()}</Button>
				<Button variant="destructive" onclick={deleteNode}>{m.file_delete()}</Button>
			</div>
		</div>
	{:else if (node.attrs.type as string).startsWith('image/')}
		{#if node.attrs.src}
			<div class="relative h-max w-max">
				<img
					class="border-accent border"
					src={node.attrs.mode === 'storage'
						? `${import.meta.env.VITE_API_URL}/api/v2/courses/0/files/${node.attrs.src}?token=${node.attrs.fileToken ?? extension.options.filesToken}`
						: node.attrs.src}
					alt={node.attrs.alt}
					style="width: {node.attrs.width}px"
					height="auto"
				/>
			</div>
		{:else}
			<span class="border border-red-500">No image</span>
		{/if}
	{:else}
		<div class="flex items-center gap-4 rounded-2xl border p-4">
			{m.attachment()}:

			{#if node.attrs.label}
				{node.attrs.label} ({node.attrs.originalFilename})
			{:else}
				{node.attrs.originalFilename}
			{/if}
			<Button variant="default" onclick={downloadFile}>{m.file_download()}</Button>
		</div>
	{/if}
</NodeViewWrapper>
