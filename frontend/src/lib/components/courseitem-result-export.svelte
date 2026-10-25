<script lang="ts">
	import { page } from '$app/state';
	import {
		RoundingMode,
		StudyFormEnum,
		type CourseItemDTO,
		type CourseItemListResponse,
		type TermGradeExportRequest,
		type GradeExportRequest,
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { m } from '$lib/paraglide/messages';
	import { TermGradeExportRequestSchema } from '$lib/schemas_static';
	import { API } from '$lib/services/api.svelte';
	import { cn, enumToOptions } from '$lib/utils';
	import { toast } from 'svelte-sonner';
	import { Button } from './ui/button';
	import { onMount } from 'svelte';

	let {
		courseItemTree,
		termId,
		preselectItemID,
	}: {
		courseItemTree: CourseItemListResponse;
		termId?: number | string;
		preselectItemID?: number | string;
	} = $props();

	function recursiveMap(items: CourseItemDTO[], previous: string = ''): Form.SelectOptions {
		return items.map((row) => {
			const display = previous != '' ? previous + ' -> ' + row.name : row.name;
			return {
				value: String(row.id),
				display: display,
				childs: recursiveMap(row.children, display),
			};
		});
	}

	$effect(() => {
		let fulltime: CourseItemDTO[] = [];
		let combined: CourseItemDTO[] = [];
		courseItemTree.items.forEach((element) => {
			if (element.studyForm == StudyFormEnum.COMBINED) {
				combined.push(element);
			} else {
				fulltime.push(element);
			}
		});

		options = [
			{
				value: `__header_${StudyFormEnum.FULLTIME}`,
				display: m.study_form_enum({ value: StudyFormEnum.FULLTIME }),
				enabled: false,
				childs: recursiveMap(fulltime, m.study_form_enum({ value: StudyFormEnum.FULLTIME })),
			},
			{
				value: `__header_${StudyFormEnum.COMBINED}`,
				display: m.study_form_enum({ value: StudyFormEnum.COMBINED }),
				enabled: false,
				childs: recursiveMap(combined, m.study_form_enum({ value: StudyFormEnum.COMBINED })),
			},
		];
	});

	let options = $state<Form.SelectOptions>([]);

	const defaultFormData: {
		courseItems: string[];
		sumUp: boolean;
		roundMode: RoundingMode;
		termId: 0;
	} = {
		courseItems: [],
		sumUp: false,
		roundMode: RoundingMode.ROUND,
		termId: 0,
	};
	let form = $state(Form.createForm(TermGradeExportRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<void> {
		if (termId) {
			API.request<TermGradeExportRequest, Blob>(
				`/api/v2/courses/${page.params.courseId}/export/grades`,
				{
					method: 'POST',
					body: {
						courseItems:
							form.fields.courseItems?.map((el) => {
								return Number(el);
							}) ?? [],
						sumUp: form.fields.sumUp,
						roundMode: form.fields.roundMode as RoundingMode,
						termId: Number(termId),
					},
				},
				fetch,
				true,
			).then(() => {
				toast.success(m.toast_success_export());
			});
		} else {
			API.request<GradeExportRequest, Blob>(
				`/api/v2/courses/${page.params.courseId}/export/grades`,
				{
					method: 'POST',
					body: {
						courseItems:
							form.fields.courseItems?.map((el) => {
								return Number(el);
							}) ?? [],
						sumUp: form.fields.sumUp,
						roundMode: form.fields.roundMode as RoundingMode,
					},
				},
				fetch,
				true,
			).then(() => {
				toast.success(m.toast_success_export());
			});
		}
	}

	onMount(() => {
		if (preselectItemID) {
			form.fields.courseItems.push(String(preselectItemID));
		}
		console.log('preselecting:', courseItemTree);
	});
</script>

{#snippet exportButton()}
	<Button type="submit">{m.export()}</Button>
{/snippet}

<div class="flex flex-col gap-4">
	<div
		class={cn(
			'flex w-full flex-col gap-4 rounded-lg border px-4 py-3 text-sm has-[>svg]:grid-cols-[calc(var(--spacing)*4)_1fr] has-[>svg]:gap-x-3 [&>svg]:size-4 [&>svg]:translate-y-0.5 [&>svg]:text-current',
			'bg-card border-yellow-500 text-yellow-500 *:data-[slot=alert-description]:text-yellow-500/90 [&>svg]:text-current',
		)}
	>
		<div class="flex flex-row justify-between">
			<h1 class="text-xl">{m.courseitems_export()}</h1>
		</div>
		<Form.Root
			bind:form
			onsubmit={handleSubmit}
			additionalButtons={exportButton}
			hideDefaultbutton
			class="text-accent-foreground flex"
		>
			<Form.MultiSelect
				title={m.export_items_select()}
				id="export_select"
				name="export_select"
				class="col-span-2"
				wide={true}
				bind:value={form.fields.courseItems}
				error={form.errors.courseItems}
				bind:options
			></Form.MultiSelect>
			<div class="grid grid-cols-2">
				<Form.Checkbox
					title={m.export_sum_points()}
					id="sumup"
					name="sumup"
					bind:value={form.fields.sumUp}
					error={form.errors.sumUp}
				></Form.Checkbox>
				<Form.SingleSelect
					title={m.export_rounding()}
					id="roundmode"
					name="roundmode"
					options={enumToOptions(RoundingMode, m.rounding_mode_enum)}
					bind:value={form.fields.roundMode}
					error={form.errors.roundMode}
				></Form.SingleSelect>
			</div>
		</Form.Root>
	</div>
</div>
