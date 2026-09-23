<script lang="ts">
	/* eslint-disable svelte/no-at-html-tags */
	import type { JSONContent } from '@tiptap/core';
	import { cn } from '$lib/utils';
	import TiptapRendererDetail from './tiptap-renderer-detail.svelte';
	import katex from 'katex';
	import CodeBlock from '../ui/code-block/code-block.svelte';
	import { resize } from '@svelte-put/resize';
	import { Button } from '../ui/button';
	import { API } from '$lib/services/api.svelte';
	import { toast } from 'svelte-sonner';
	import { m } from '$lib/paraglide/messages';

	let {
		jsonContent,
		courseId,
		filesToken,
	}: {
		jsonContent?: JSONContent;
		courseId: string | number;
		filesToken: string;
	} = $props();

	function isVisiblyEmpty(str?: string) {
		if (!str) return true;

		const cleaned = str.replace(/[\s\u200B-\u200D\uFEFF]/g, '');
		return cleaned.length === 0;
	}

	async function downloadFile(src: string, mode: string) {
		console.log(src, mode);
		try {
			await API.request<null, Blob>(
				mode === 'storage'
					? `${import.meta.env.VITE_API_URL}/api/v2/courses/${courseId ?? 0}/files/${src}`
					: src,
				{
					method: 'GET',
					searchParams: {
						token: filesToken,
					},
				},
				null,
				true,
			);
		} catch (err) {
			toast.error('Download failed');
			console.error(err);
		}
	}
</script>

{#snippet renderBlock(jsonContent?: JSONContent | undefined)}
	{#if jsonContent}
		{#if jsonContent.type == 'text'}
			{#if jsonContent.marks && jsonContent.marks.length > 0}
				{@const mark = jsonContent.marks[0]}
				{@const rest = {
					...jsonContent,
					marks: jsonContent.marks.slice(1),
				}}
				{#if mark.type == 'highlight'}
					<span class="dark:text-accent bg-amber-200">
						{@render renderBlock(rest)}
					</span>
				{:else if mark.type == 'subscript'}
					<sub>
						{@render renderBlock(rest)}
					</sub>
				{:else if mark.type == 'superscript'}
					<sup>
						{@render renderBlock(rest)}
					</sup>
				{:else if mark.type == 'strike'}
					<span class="line-through">
						{@render renderBlock(rest)}
					</span>
				{:else if mark.type == 'bold'}
					<span class="font-bold">
						{@render renderBlock(rest)}
					</span>
				{:else if mark.type == 'underline'}
					<span class="underline">
						{@render renderBlock(rest)}
					</span>
				{:else if mark.type == 'italic'}
					<span class="italic">
						{@render renderBlock(rest)}
					</span>
				{:else if mark.type == 'link'}
					<a
						href={mark.attrs?.href}
						target={mark.attrs?.target}
						rel={mark.attrs?.rel}
						class="underline"
					>
						{@render renderBlock(rest)}
					</a>
				{:else}
					<span class="text-red-500">{JSON.stringify(mark)}</span>
				{/if}
			{:else if isVisiblyEmpty(jsonContent.text)}
				<br />
			{:else}
				{jsonContent.text}
			{/if}
		{:else if jsonContent.type == 'hardBreak'}
			<br />
		{:else if jsonContent.type == 'heading'}
			<h1
				class={cn(
					jsonContent.attrs?.level == 1 ? 'text-2xl' : '',
					jsonContent.attrs?.level == 2 ? 'text-xl' : '',
					jsonContent.attrs?.level == 3 ? 'text-lg' : '',
					jsonContent.attrs?.textAlign == 'right' ? 'text-right' : '',
					jsonContent.attrs?.textAlign == 'left' ? 'text-left' : '',
					jsonContent.attrs?.textAlign == 'center' ? 'text-center' : '',
					jsonContent.attrs?.textAlign == 'justify' ? 'text-justify' : '',
				)}
			>
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{/each}
			</h1>
		{:else if jsonContent.type == 'paragraph'}
			<p
				class={cn(
					jsonContent.attrs?.textAlign == 'right' ? 'text-right' : '',
					jsonContent.attrs?.textAlign == 'left' ? 'text-left' : '',
					jsonContent.attrs?.textAlign == 'center' ? 'text-center' : '',
					jsonContent.attrs?.textAlign == 'justify' ? 'text-justify' : '',
				)}
			>
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{:else}
					<br />
				{/each}
			</p>
		{:else if jsonContent.type == 'custom-image'}
			{#if jsonContent.attrs?.type && (jsonContent.attrs?.type as string).startsWith('image/')}
				<div
					class="my-4 w-fit resize-x overflow-auto"
					use:resize
					style="width: {jsonContent.attrs?.width}px"
				>
					<img
						src={jsonContent.attrs?.mode === 'storage'
							? `${import.meta.env.VITE_API_URL}/api/v2/courses/${courseId ?? 0}/files/${jsonContent.attrs?.src}?token=${filesToken}`
							: jsonContent.attrs?.src}
						alt={jsonContent.attrs?.label}
						class="my-4 w-full"
					/>
				</div>
			{:else}
				<div class="flex items-center gap-4 rounded-2xl border p-4">
					{m.attachment()}:
					{#if jsonContent.attrs?.label}
						{jsonContent.attrs?.label} ({jsonContent.attrs?.originalFilename})
					{:else}
						{jsonContent.attrs?.originalFilename}
					{/if}
					<Button
						variant="default"
						onclick={() => downloadFile(jsonContent.attrs?.src, jsonContent.attrs?.mode)}
						>{m.file_download()}</Button
					>
				</div>
			{/if}
		{:else if jsonContent.type == 'table'}
			<div class="w-full overflow-scroll">
				<table class="border">
					{#each jsonContent.content ?? [] as innerContent, i (i)}
						{@render renderBlock(innerContent)}
					{/each}
				</table>
			</div>
		{:else if jsonContent.type == 'tableRow'}
			<tr class="border">
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{/each}
			</tr>
		{:else if jsonContent.type == 'tableHeader'}
			<th
				class="border p-2"
				colspan={jsonContent.attrs?.colspan}
				rowspan={jsonContent.attrs?.rowspan}
				style="width:{jsonContent.attrs?.colwidth}px"
			>
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{/each}
			</th>
		{:else if jsonContent.type == 'tableCell'}
			<td
				class="border p-2"
				colspan={jsonContent.attrs?.colspan}
				rowspan={jsonContent.attrs?.rowspan}
				style="width:{jsonContent.attrs?.colwidth}px"
			>
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{/each}
			</td>
		{:else if jsonContent.type == 'orderedList'}
			<ol start={jsonContent.attrs?.start ?? 1}>
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{/each}
			</ol>
		{:else if jsonContent.type == 'bulletList'}
			<ul>
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{/each}
			</ul>
		{:else if jsonContent.type == 'listItem'}
			<li class="ml-5 list-disc">
				{#each jsonContent.content ?? [] as innerContent, i (i)}
					{@render renderBlock(innerContent)}
				{/each}
			</li>
		{:else if jsonContent.type == 'inlineMath'}
			{#if jsonContent.attrs && jsonContent.attrs.latex}
				{@html katex.renderToString(jsonContent.attrs?.latex)}
			{/if}
		{:else if jsonContent.type == 'blockMath'}
			<div class="w-full py-6 text-center">
				{#if jsonContent.attrs && jsonContent.attrs.latex}
					{@html katex.renderToString(jsonContent.attrs?.latex)}
				{/if}
			</div>
		{:else if jsonContent.type == 'details'}
			<TiptapRendererDetail {jsonContent} {courseId} {filesToken}></TiptapRendererDetail>
		{:else if jsonContent.type == 'codeBlock'}
			{#if jsonContent.attrs?.filename}
				<div class="my-4 w-fit resize-x overflow-auto" use:resize>
					<img
						src={`${import.meta.env.VITE_API_URL}/api/v2/courses/${courseId ?? 0}/files/${jsonContent.attrs?.filename}?token=${filesToken}`}
						alt={jsonContent.attrs?.alt}
						class="w-full bg-white"
					/>
				</div>
			{:else if jsonContent.content?.length == 1}
				<CodeBlock code={jsonContent.content[0].text ?? ''}></CodeBlock>
			{/if}
		{:else if jsonContent.type == 'doc'}
			{#each jsonContent.content ?? [] as innerContent, i (i)}
				{@render renderBlock(innerContent)}
			{/each}
		{:else}
			<p class="text-red-500">{JSON.stringify(jsonContent)}</p>
		{/if}
	{/if}
{/snippet}
{@render renderBlock(jsonContent)}
