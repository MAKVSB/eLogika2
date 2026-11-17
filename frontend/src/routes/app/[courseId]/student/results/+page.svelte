<script lang="ts">
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import * as Table from '$lib/components/ui/table/index.js';
	import { m } from '$lib/paraglide/messages';
	import CourseItemDisplay from './CourseItemDisplay.svelte';
	import * as Tooltip from '$lib/components/ui/tooltip/index.js';
	import { getLocale } from '$lib/paraglide/runtime';
	import Button from '$lib/components/ui/button/button.svelte';
	import { resolve } from '$app/paths';
	import { formatDateTime } from '$lib/utils';
	import { AttendanceRequirementUnitEnum, type AttendanceRequirement } from '$lib/api_types';

	let { data, params } = $props();

	function attendancePercent(attended: number, total: number): number {
		if (total <= 0) return 0;
		return Math.round((attended / total) * 100);
	}

	// null = no requirement was set for this course/study form, so there is nothing to compare against.
	function attendanceMeetsRequirement(
		attended: number,
		total: number,
		required: AttendanceRequirement,
	): boolean | null {
		if (required.value <= 0) return null;
		if (required.unit === AttendanceRequirementUnitEnum.COUNT) {
			return attended >= required.value;
		}
		return attendancePercent(attended, total) >= required.value;
	}

	function attendanceRequiredLabel(required: AttendanceRequirement): string {
		if (required.value <= 0) return '-';
		return `${required.value} ${m.attendance_requirement_unit_enum({ value: required.unit })}`;
	}
</script>

{#snippet TableHeader()}
	<Table.Row>
		<Table.Head>{m.course_item_name()}</Table.Head>
		<Table.Head>{m.course_item_type()}</Table.Head>
		<Table.Head>{m.points()}</Table.Head>
		<Table.Head>{m.course_item_mandatory()}</Table.Head>
		<Table.Head>{m.course_item_passed()}</Table.Head>
		<Table.Head>{m.course_item_includeinsum()}</Table.Head>
		<Table.Head>{m.course_item_tries()}</Table.Head>
	</Table.Row>
{/snippet}

{#snippet TableHeaderAttendance()}
	<Table.Row>
		<Table.Head></Table.Head>
		<Table.Head>{m.attendance_attended()}</Table.Head>
		<Table.Head>{m.attendance_total()}</Table.Head>
		<Table.Head>{m.attendance_percentage()}</Table.Head>
		<Table.Head>{m.attendance_required()}</Table.Head>
	</Table.Row>
{/snippet}

{#snippet AttendanceRow(
	label: string,
	attended: number,
	total: number,
	required: AttendanceRequirement,
)}
	{@const meetsRequirement = attendanceMeetsRequirement(attended, total, required)}
	<Table.Row>
		<Table.Cell>{label}</Table.Cell>
		<Table.Cell>{attended}</Table.Cell>
		<Table.Cell>{total}</Table.Cell>
		<Table.Cell
			class={meetsRequirement === null ? '' : meetsRequirement ? 'text-green-500' : 'text-red-500'}
		>
			{attendancePercent(attended, total)}%
		</Table.Cell>
		<Table.Cell>{attendanceRequiredLabel(required)}</Table.Cell>
	</Table.Row>
{/snippet}

{#snippet TableHeaderResults()}
	<Table.Row>
		<Table.Head>{m.courseitem_result_name()}</Table.Head>
		<Table.Head>{m.courseitem_result_group()}</Table.Head>
		<Table.Head>{m.term()}</Table.Head>
		<Table.Head>{m.points()}</Table.Head>
		<Table.Head>{m.updatedby()}</Table.Head>
		<Table.Head>{m.result_selected()}</Table.Head>
		<Table.Head>{m.actions()}</Table.Head>
	</Table.Row>
{/snippet}

<div class="flex flex-col gap-8">
	{#await data.courseItems}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<div class="flex flex-col gap-4">
			<h1 class="text-2xl">{m.menu_student_results()}:</h1>
			<Table.Root>
				<Table.Header class="bg-muted/50 border-t font-medium">
					{@render TableHeader()}
				</Table.Header>
				<Table.Body>
					{#each staticResourceData.items as item (item.id)}
						<CourseItemDisplay {item}></CourseItemDisplay>
					{/each}
				</Table.Body>
				<Table.Footer>
					{@render TableHeader()}
					<Table.Row>
						<Table.Cell>{m.points_total()}</Table.Cell>
						<Table.Cell></Table.Cell>
						<Table.Cell>
							<Tooltip.Provider>
								<Tooltip.Root>
									<Tooltip.Trigger
										class={staticResourceData.totalPassed ? 'text-green-500' : 'text-red-500'}
										>{staticResourceData.totalPoints > staticResourceData.totalMax
											? staticResourceData.totalMax
											: staticResourceData.totalPoints}</Tooltip.Trigger
									>
									<Tooltip.Content>
										<p>
											{m.points_min()}: {staticResourceData.totalMin}
											<br />
											{m.points_max()}: {staticResourceData.totalMax}
											<br />
											{m.points_real()}: {staticResourceData.totalPoints}
										</p>
									</Tooltip.Content>
								</Tooltip.Root>
							</Tooltip.Provider>
						</Table.Cell>
						<Table.Cell></Table.Cell>
						<Table.Cell>{m.yes_no({ value: String(staticResourceData.totalPassed) })}</Table.Cell>
						<Table.Cell></Table.Cell>
						<Table.Cell></Table.Cell>
					</Table.Row>
				</Table.Footer>
			</Table.Root>
		</div>

		{#if staticResourceData.attendance}
			<div class="flex flex-col gap-4">
				<h1 class="text-2xl">{m.attendance_title()}:</h1>
				<Table.Root>
					<Table.Header class="bg-muted/50 border-t font-medium">
						{@render TableHeaderAttendance()}
					</Table.Header>
					<Table.Body>
						{@render AttendanceRow(
							m.attendance_lectures(),
							staticResourceData.attendance.attendedLectures,
							staticResourceData.attendance.totalLectures,
							staticResourceData.attendance.requiredLectures,
						)}
						{@render AttendanceRow(
							m.attendance_exercises(),
							staticResourceData.attendance.attendedExercises,
							staticResourceData.attendance.totalExercises,
							staticResourceData.attendance.requiredExercises,
						)}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}

		<div class="flex flex-col gap-4">
			<h1 class="text-2xl">{m.results_testactivities()}:</h1>
			<Table.Root>
				<Table.Header class="bg-muted/50 border-t font-medium">
					{@render TableHeaderResults()}
				</Table.Header>
				<Table.Body>
					{#each staticResourceData.results as result (result.id)}
						<Table.TableRow>
							<Table.Cell>{result.courseItemName}</Table.Cell>
							<Table.Cell>{result.courseItemGroupName}</Table.Cell>
							<Table.Cell>
								<Tooltip.Provider>
									<Tooltip.Root>
										<Tooltip.Trigger>{result.termName}</Tooltip.Trigger>
										<Tooltip.Content class="grid grid-cols-2">
											<p>Active from:</p>
											<p>
												{formatDateTime(result.termActiveFrom, getLocale())}
											</p>
											<p>Active to:</p>
											<p>
												{formatDateTime(result.termActiveTo, getLocale())}
											</p>
											<p>Instance started at:</p>
											<p>
												{formatDateTime(result.instanceStartTime, getLocale())}
											</p>
										</Tooltip.Content>
									</Tooltip.Root>
								</Tooltip.Provider>
							</Table.Cell>
							<Table.Cell
								>{result.points}
								{#if !result.final}*{/if}
							</Table.Cell>
							<Table.Cell>
								<Tooltip.Provider>
									<Tooltip.Root>
										<Tooltip.Trigger>{result.updatedBy}</Tooltip.Trigger>
										<Tooltip.Content>
											<p>
												{formatDateTime(result.updatedAt, getLocale())}
											</p>
										</Tooltip.Content>
									</Tooltip.Root>
								</Tooltip.Provider>
							</Table.Cell>
							<Table.Cell>{m.yes_no({ value: result.selected ? 'true' : 'false' })}</Table.Cell>
							<Table.Cell>
								{#if result.activityInstanceId}
									<Button
										variant="default"
										href={resolve(
											'/app/[courseId]/student/activities/[courseItemId]/[instanceId]',
											{
												...params,
												courseItemId: String(result.courseItemId),
												instanceId: String(result.activityInstanceId),
											},
										)}
									>
										{m.view()}
									</Button>
								{:else if result.testInstanceId}
									<Button
										variant="default"
										href={resolve('/app/[courseId]/student/tests/[instanceId]', {
											...params,
											instanceId: String(result.testInstanceId),
										})}
									>
										{m.view()}
									</Button>
								{:else}
									<Button variant="default" disabled>
										{m.view()}
									</Button>
								{/if}
							</Table.Cell>
						</Table.TableRow>
					{/each}
				</Table.Body>
				<Table.Footer>
					{#if staticResourceData.results.length > 10}
						{@render TableHeaderResults()}
					{/if}
				</Table.Footer>
			</Table.Root>
		</div>
		<div>
			<hr />
			<p>* : {m.result_not_final()}</p>
		</div>
	{/await}
</div>
