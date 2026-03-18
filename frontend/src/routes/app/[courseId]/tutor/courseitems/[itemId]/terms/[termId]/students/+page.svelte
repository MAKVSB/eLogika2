<script lang="ts">
	import DataTable from '$lib/components/ui/data-table/data-table-component.svelte';
	import { tableConfig } from './schema.svelte';
	import {
		type CourseItemDTO,
		CourseItemTypeEnum,
		type JoinedStudentDTO,
		RoundingMode,
		StudyFormEnum,
		type TermGradeExportRequest
	} from '$lib/api_types';
	import * as Form from '$lib/components/ui/form';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { API } from '$lib/services/api.svelte';
	import { Button, buttonVariants } from '$lib/components/ui/button';
	import Loader from '$lib/components/ui/loader/loader.svelte';
	import { m } from '$lib/paraglide/messages';
	import { cn, enumToOptions } from '$lib/utils';
	import { GradeExportRequestSchema } from '$lib/schemas_static';
	import { toast } from 'svelte-sonner';
	import SignoutMulti from './SignoutMulti.svelte';
	import AddUserDialog from './UserAddDialog/UserAddDialog.svelte';
	import * as Dialog from '$lib/components/ui/dialog';

	let rowItems: JoinedStudentDTO[] = $state([]);
	let rowCount: number = $state(0);
	let printRunning: boolean = $state(false);

	let { data } = $props();

	let addStudentModalOpen = $state(false);
	let showHistory = $state(data.showHistory);

	$effect(() => {
		data.students
			.then((res) => {
				rowItems = res.items;
				rowCount = res.itemsCount;
			})
			.catch(() => {});
	});

	function print() {
		printRunning = true;

		API.request<any, Blob>(
			`/api/v2/courses/${page.params.courseId}/print/term/${page.params.termId}`,
			{
				method: 'POST'
			},
			fetch
		)
			.then((res) => {
				const url = URL.createObjectURL(res);
				window.open(url); // opens in new tab
			})
			.catch(() => {})
			.finally(() => {
				printRunning = false;
			});
	}

	function recursiveMap(items: CourseItemDTO[], previous: string = ''): Form.SelectOptions {
		return items.map((row) => {
			const display = previous != '' ? previous + ' -> ' + row.name : row.name;
			return {
				value: String(row.id),
				display: display,
				childs: recursiveMap(row.children, display),
				enabled: row.type != CourseItemTypeEnum.GROUP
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
		let request = API.request<TermGradeExportRequest, Blob>(
			`/api/v2/courses/${page.params.courseId}/export/term`,
			{
				method: 'POST',
				body: {
					courseItems: form.fields.courseItems.map((el) => {
						return Number(el);
					}),
					sumUp: form.fields.sumUp,
					roundMode: form.fields.roundMode,
					termId: Number(page.params.termId)
				}
			},
			null,
			true
		);
		return request.then((res) => {
			toast.success('Export succesfull');
		});
	}
</script>

{#snippet exportButton()}
	<Button type="submit">{m.export()}</Button>
{/snippet}

<div class="flex flex-col gap-8">
	<div class="flex flex-row justify-between">
		<h1 class="text-2xl">Signed students</h1>
		<div class="flex gap-2"></div>
	</div>
	<div class="flex flex-row justify-between">
		<Form.Checkbox
			title="Show history"
			name="showHistory"
			id="showHistory"
			bind:value={showHistory}
			error=""
			onclick={() => {
				const newUrl = new URL(page.url);
				if (page.url.searchParams.get('showHistory') == null) {
					newUrl.searchParams.set('showHistory', 'true');
				} else {
					newUrl.searchParams.delete('showHistory');
				}
				goto(newUrl, { replaceState: true });
			}}
		></Form.Checkbox>
		<div class="flex flex-col gap-4">
			<div class="justify-end text-right">
				<Dialog.Root bind:open={addStudentModalOpen}>
					<Dialog.Trigger class={buttonVariants({ variant: 'outline' })}
						>{m.class_student_add()}</Dialog.Trigger
					>
					{#if addStudentModalOpen}
						<AddUserDialog></AddUserDialog>
					{/if}
				</Dialog.Root>
			</div>

			<SignoutMulti
				courseId={page.params.courseId}
				itemId={page.params.itemId}
				termId={page.params.termId}
			></SignoutMulti>
		</div>
	</div>
	<DataTable data={rowItems} {rowCount} {...tableConfig} />
	<div class="flex justify-end gap-4">
		<Button onclick={() => print()} disabled={printRunning}>
			{#if printRunning}
				<Loader></Loader>
			{/if}
			{m.term_print_signed_students()}
		</Button>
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
