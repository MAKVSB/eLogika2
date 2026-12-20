<script lang="ts">
	import { onDestroy } from 'svelte';
	import { API } from '$lib/services/api.svelte';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';

	import * as Table from '$lib/components/ui/table/index.js';
	import DateRange from '$lib/components/date-range.svelte';
	import type {
		StudentTermDTO,
		StudentTermsListResponse,
		TermsJoinRequest,
		TermsJoinResponse,
		TermsLeaveRequest,
		TermsLeaveResponse,
	} from '$lib/api_types';
	import Button from '$lib/components/ui/button/button.svelte';
	import { m } from '$lib/paraglide/messages';
	import { invalidate } from '$app/navigation';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import Label from '$lib/components/ui/label/label.svelte';

	let { data, params } = $props();

	let courseId = $derived<string>(params.courseId);
	let isLoading = $state(true);

	let lastData: StudentTermsListResponse = $state({
		items: [],
		itemsCount: 0,
	});

	let autoUpdate = $state(false);
	let autoUpdateInterval: NodeJS.Timeout | undefined = $state();

	$effect(() => {
		if (autoUpdate && !autoUpdateInterval) {
			autoUpdateInterval = setInterval(() => {
				invalidate((url) => {
					return url.href.endsWith('/terms');
				});
			}, 1000);
		} else if (!autoUpdate) {
			clearInterval(autoUpdateInterval);
			autoUpdateInterval = undefined;
		}
	});

	$effect(() => {
		data.terms
			.then((res) => {
				lastData = res;
				isLoading = false;
			})
			.catch(() => {});
	});

	const getItemClass = (item: StudentTermDTO) => {
		if (item.joined) {
			if (item.canJoin || item.canLeave) {
				return 'bg-green-200 hover:bg-green-100 dark:bg-green-800';
			} else {
				return 'bg-green-200 hover:bg-green-100 opacity-50 dark:bg-green-900';
			}
		} else {
			if (item.canJoin || item.canLeave) {
				return '';
			} else {
				return 'opacity-50';
			}
		}
	};

	const joinTerm = async (term: StudentTermDTO) => {
		await API.request<TermsJoinRequest, TermsJoinResponse>(
			`/api/v2/courses/${courseId}/items/${term.courseItemId}/terms/${term.id}/students`,
			{
				method: 'POST',
			},
		)
			.then(() => {
				invalidate((url) => {
					return url.href.endsWith('/terms');
				});
			})
			.catch(() => {});
	};

	const leaveTerm = async (term: StudentTermDTO) => {
		await API.request<TermsLeaveRequest, TermsLeaveResponse>(
			`/api/v2/courses/${courseId}/items/${term.courseItemId}/terms/${term.id}/students`,
			{
				method: 'DELETE',
			},
		)
			.then(() => {
				invalidate((url) => {
					return url.href.endsWith('/terms');
				});
			})
			.catch(() => {});
	};

	let showPast = $state(false);

	const isPast = (item: StudentTermDTO) => new Date(item.activeTo).getTime() < Date.now();

	// Joined terms are shown in their own table and also inside their group
	let joinedTerms = $derived(lastData.items.filter((item) => item.joined));

	// Group terms by top-level (root) course item, groups ordered by root item ID
	let groups = $derived.by(() => {
		const map = new Map<number, { id: number; name: string; items: StudentTermDTO[] }>();
		for (const item of lastData.items) {
			if (!showPast && isPast(item) && !item.joined) continue;
			let group = map.get(item.rootItemId);
			if (!group) {
				group = { id: item.rootItemId, name: item.rootItemName, items: [] };
				map.set(item.rootItemId, group);
			}
			group.items.push(item);
		}
		return [...map.values()].sort((a, b) => a.id - b.id);
	});

	onDestroy(() => {
		if (autoUpdateInterval) {
			clearInterval(autoUpdateInterval);
		}
	});
</script>

{#snippet TableHeader()}
	<Table.Row>
		<Table.Head>{m.term_name()}</Table.Head>
		<Table.Head>{m.term_activityname()}</Table.Head>
		<Table.Head>{m.term_active()}</Table.Head>
		<Table.Head>{m.term_signin()}</Table.Head>
		<Table.Head>{m.term_signout()}</Table.Head>
		<Table.Head>{m.term_classroom()}</Table.Head>
		<Table.Head>{m.term_students()}</Table.Head>
		<Table.Head>{m.actions()}</Table.Head>
	</Table.Row>
{/snippet}

{#snippet TermsTable(items: StudentTermDTO[], emptyText: string)}
	<Table.Root>
		<Table.Header class="bg-muted/50 border-t font-medium">
			{@render TableHeader()}
		</Table.Header>
		<Table.Body>
			{#if items.length === 0}
				<Table.Row>
					<Table.Cell colspan={8}>{emptyText}</Table.Cell>
				</Table.Row>
			{:else}
				{#each items as item (item.id)}
					<Table.Row class={getItemClass(item)}>
						<Table.Cell>{item.name}</Table.Cell>
						<Table.Cell>
							{#if item.courseItemGroupName}
								<div class="text-muted-foreground text-xs">{item.courseItemGroupName}</div>
							{/if}
							<div>{item.courseItemName}</div>
						</Table.Cell>
						<Table.Cell>
							<DateRange start={item.activeFrom} end={item.activeTo}></DateRange>
						</Table.Cell>
						<Table.Cell>
							<DateRange start={item.signInFrom} end={item.signInTo}></DateRange>
						</Table.Cell>
						<Table.Cell>
							<DateRange start={item.signOutFrom} end={item.signOutTo}></DateRange>
						</Table.Cell>
						<Table.Cell>{item.classroom}</Table.Cell>
						<Table.Cell>
							{item.studentsJoined}/{item.studentsMax}
						</Table.Cell>
						<Table.Cell>
							{#if item.joined}
								<Button disabled={!item.canLeave} onclick={() => leaveTerm(item)}
									>{m.term_leave()}</Button
								>
							{:else}
								<Button disabled={!item.canJoin} onclick={() => joinTerm(item)}
									>{m.term_join()}</Button
								>
							{/if}
						</Table.Cell>
					</Table.Row>
				{/each}
			{/if}
		</Table.Body>
		{#if items.length > 10}
			<Table.Footer>
				{@render TableHeader()}
			</Table.Footer>
		{/if}
	</Table.Root>
{/snippet}

<div class="flex flex-col">
	{#if isLoading}
		<Pageloader></Pageloader>
	{:else}
		<div class="flex flex-row justify-between">
			<h1 class="text-2xl">{m.term_student_title()}:</h1>
		</div>

		<div class="flex flex-col gap-4">
			<div class="flex justify-end gap-4">
				<div class="flex items-center gap-2">
					<Checkbox bind:checked={showPast} name="showPast" id="showPast"></Checkbox>
					<Label for="showPast">{m.term_student_show_past()}</Label>
				</div>
				<div class="flex items-center gap-2">
					<Checkbox bind:checked={autoUpdate} name="periodicUpdates" id="periodicUpdates"
					></Checkbox>
					<Label for="periodicUpdates">{m.toggle_periodic_update()}</Label>
				</div>
			</div>

			<section class="flex flex-col gap-2">
				<h2 class="text-xl">{m.term_student_joined_title()}</h2>
				{@render TermsTable(joinedTerms, m.term_student_no_joined())}
			</section>

			{#if groups.length === 0}
				{@render TermsTable([], m.no_items_found())}
			{:else}
				{#each groups as group (group.id)}
					<section class="flex flex-col gap-2">
						<h2 class="text-xl">{group.name}</h2>
						{@render TermsTable(group.items, m.no_items_found())}
					</section>
				{/each}
			{/if}
		</div>
	{/if}
</div>
