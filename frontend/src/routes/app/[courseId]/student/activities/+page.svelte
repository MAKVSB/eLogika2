<script lang="ts">
	import { API, ApiError } from '$lib/services/api.svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';

	import * as Table from '$lib/components/ui/table/index.js';
	import DateRange from '$lib/components/date-range.svelte';
	import {
		type ListAvailableActivitiesResponse,
		type StudentTestDTO,
		type TestInstancePrepareRequest,
		type TestInstancePrepareResponse
	} from '$lib/api_types';
	import Button from '$lib/components/ui/button/button.svelte';
	import { m } from '$lib/paraglide/messages';
	import { goto, invalidate } from '$app/navigation';
	import { base } from '$app/paths';

	let courseId = $derived<string>(page.params.courseId);
	let isLoading = $state(true);

	let { data } = $props();
	let lastData: ListAvailableActivitiesResponse = $state({
		instances: [],
		items: []
	});

	$effect(() => {
		data.tests
			.then((res) => {
				lastData = res;
				isLoading = false;
			})
			.catch(() => {});
	});

	const startInstance = async (item: StudentTestDTO) => {
		await API.request<TestInstancePrepareRequest, TestInstancePrepareResponse>(
			`/api/v2/courses/${courseId}/activities/prepare`,
			{
				method: 'PUT',
				body: {
					termId: item.termId,
					courseItemId: item.courseItemId
				}
			}
		)
			.then((res) => {
				invalidate((url) => {
					return url.href.endsWith('/activities/available');
				});
				goto('activities/' + res.instanceId);
			})
			.catch(() => {});
	};
</script>

{#snippet TableHeader()}
	<Table.Row>
		<Table.Head>{m.activity_title_listing()}</Table.Head>
		<Table.Head>{m.term()}</Table.Head>
		<Table.Head>{m.attempts_left()}</Table.Head>
		<Table.Head>{m.term_active_range()}</Table.Head>
		<Table.Head>{m.actions()}</Table.Head>
	</Table.Row>
{/snippet}
{#snippet TableHeaderRunning()}
	<Table.Row>
		<Table.Head>{m.activity_title_listing()}</Table.Head>
		<Table.Head>{m.term()}</Table.Head>
		<Table.Head>{m.activity_editable_until()}</Table.Head>
		<Table.Head>{m.actions()}</Table.Head>
	</Table.Row>
{/snippet}
<div class="flex flex-col gap-8">
	{#if isLoading}
		<Pageloader></Pageloader>
	{:else}
		<div class="flex flex-row justify-between">
			<h1 class="text-2xl">Available activities:</h1>
		</div>

		<div class="flex flex-col gap-4">
			<h2 class="text-xl">{m.activities_submitted()}</h2>
			<Table.Root>
				<Table.Header class="bg-muted/50 border-t font-medium">
					{@render TableHeaderRunning()}
				</Table.Header>
				<Table.Body>
					{@const filtered = lastData.instances}
					{#if filtered.length === 0}
						<Table.Row>
							<Table.Cell colspan={7}>{m.no_items_found()}</Table.Cell>
						</Table.Row>
					{:else}
						{#each filtered as item}
							<Table.Row>
								<Table.Cell>{item.courseItemName}</Table.Cell>
								<Table.Cell>{item.termName}</Table.Cell>
								<Table.Cell>
									{new Date(item.editableUntil).toLocaleString('cs', {
										dateStyle: 'short',
										timeStyle: 'short'
									})}
								</Table.Cell>
								<Table.Cell>
									<Button href="{base}/app/{page.params.courseId}/student/activities/{item.id}"
										>{m.activity_modify()}</Button
									>
								</Table.Cell>
							</Table.Row>
						{/each}
					{/if}
				</Table.Body>
				{#if lastData.items.length > 10}
					<Table.Footer>
						{@render TableHeaderRunning()}
					</Table.Footer>
				{/if}
			</Table.Root>
		</div>

		<div class="flex flex-col gap-4">
			<h2 class="text-xl">{m.activities_available()}</h2>
			<Table.Root>
				<Table.Header class="bg-muted/50 border-t font-medium">
					{@render TableHeader()}
				</Table.Header>
				<Table.Body>
					{@const filtered = lastData.items.filter((i) => true)}
					{#if filtered.length === 0}
						<Table.Row>
							<Table.Cell colspan={7}>{m.no_items_found()}</Table.Cell>
						</Table.Row>
					{:else}
						{#each filtered as item}
							<Table.Row class={item.canStart ? '' : 'opacity-50'}>
								<Table.Cell>{item.courseItemName}</Table.Cell>
								<Table.Cell>{item.termName}</Table.Cell>
								<Table.Cell>{item.triesLeft}</Table.Cell>
								<Table.Cell>
									<DateRange start={item.activeFrom} end={item.activeTo} showTime={true}
									></DateRange>
								</Table.Cell>
								<Table.Cell>
									<Button disabled={!item.canStart} onclick={() => startInstance(item)}>
										{m.activity_submit()}
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{/if}
				</Table.Body>
				{#if lastData.items.length > 10}
					<Table.Footer>
						{@render TableHeader()}
					</Table.Footer>
				{/if}
			</Table.Root>
		</div>
	{/if}
</div>
