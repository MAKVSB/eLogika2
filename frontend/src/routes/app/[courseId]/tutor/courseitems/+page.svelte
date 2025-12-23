<script lang="ts">
	import { page } from '$app/state';
	import CourseItems from './CourseItems/CourseItems.svelte';
	import {
		RoundingMode,
		StudyFormEnum,
		type CourseItemDTO,
		type GradeExportRequest
	} from '$lib/api_types.js';
	import * as Form from '$lib/components/ui/form';
	import { m } from '$lib/paraglide/messages.js';
	import { GradeExportRequestSchema } from '$lib/schemas_static.js';
	import { API } from '$lib/services/api.svelte.js';
	import { cn, enumToOptions } from '$lib/utils.js';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button';

	let { data } = $props();

	function recursiveMap(items: CourseItemDTO[], previous: string = ''): Form.SelectOptions {
		return items.map((row) => {
			const display = previous != '' ? previous + ' -> ' + row.name : row.name;
			return {
				value: String(row.id),
				display: display,
				childs: recursiveMap(row.children, display)
			};
		});
	}

	$effect(() => {
		data.courseItems.then((data) => {
			let fulltime: CourseItemDTO[] = [];
			let combined: CourseItemDTO[] = [];
			data.items.forEach((element) => {
				if (element.studyForm == StudyFormEnum.COMBINED) {
					combined.push(element);
				} else {
					fulltime.push(element);
				}
			});

			options = [
				{
					value: '',
					display: m.study_form_enum({ value: StudyFormEnum.FULLTIME }),
					enabled: false,
					childs: recursiveMap(fulltime, m.study_form_enum({ value: StudyFormEnum.FULLTIME }))
				},
				{
					value: '',
					display: m.study_form_enum({ value: StudyFormEnum.COMBINED }),
					enabled: false,
					childs: recursiveMap(combined, m.study_form_enum({ value: StudyFormEnum.COMBINED }))
				}
			];
		});
	});

	let options = $state<Form.SelectOptions>([]);

	const defaultFormData: {
		courseItems: string[];
		sumUp: boolean;
		roundMode: RoundingMode;
	} = {
		courseItems: [],
		sumUp: false,
		roundMode: RoundingMode.ROUND
	};
	let form = $state(Form.createForm(GradeExportRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<any> {
		let request = API.request<GradeExportRequest, Blob>(
			`/api/v2/courses/${page.params.courseId}/export/grades`,
			{
				method: 'POST',
				body: {
					courseItems: form.fields.courseItems.map((el) => {
						return Number(el);
					}),
					sumUp: form.fields.sumUp,
					roundMode: form.fields.roundMode
				}
			}
		);
		return request.then((res) => {
			try {
				const a = document.createElement('a');
				const objectUrl = URL.createObjectURL(res);
				a.href = objectUrl;
				a.download = 'export';
				document.body.appendChild(a);
				a.click();
				// Cleanup
				URL.revokeObjectURL(objectUrl);
				a.remove();
			} catch (err) {
				toast.error('Download failed');
				console.error(err);
			}

			toast.success('Export succesfull');
		});
	}
</script>

{#snippet exportButton()}
	<Button type="submit">{m.export()}</Button>
{/snippet}

<div class="flex flex-col gap-8">
	<div class="flex flex-col gap-4">
		<div class="flex flex-row justify-between">
			<h1 class="text-2xl">Course items:</h1>
		</div>
		<CourseItems canGroup={true} courseId={page.params.courseId} mode={StudyFormEnum.FULLTIME}
		></CourseItems>
		<CourseItems canGroup={true} courseId={page.params.courseId} mode={StudyFormEnum.COMBINED}
		></CourseItems>
	</div>
	<div class="flex flex-col gap-4">
		<div
			class={cn(
				'flex w-full flex-col gap-4 rounded-lg border px-4 py-3 text-sm has-[>svg]:grid-cols-[calc(var(--spacing)*4)_1fr] has-[>svg]:gap-x-3 [&>svg]:size-4 [&>svg]:translate-y-0.5 [&>svg]:text-current',
				'bg-card border-yellow-500 text-yellow-500 *:data-[slot=alert-description]:text-yellow-500/90 [&>svg]:text-current'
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
</div>
