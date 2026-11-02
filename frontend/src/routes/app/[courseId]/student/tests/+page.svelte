<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { resolve } from '$app/paths';

	import * as Table from '$lib/components/ui/table/index.js';
	import DateRange from '$lib/components/date-range.svelte';
	import {
		TestInstanceStateEnum,
		type ListAvailableTestsResponse,
		type StudentTestDTO,
		type TestInstancePrepareRequest,
		type TestInstancePrepareResponse,
	} from '$lib/api_types';
	import Button from '$lib/components/ui/button/button.svelte';
	import { m } from '$lib/paraglide/messages';
	import { invalidate } from '$app/navigation';
	import { formatDateTime } from '$lib/utils';
	import { getLocale } from '$lib/paraglide/runtime';

	let { data, params } = $props();

	let courseId = $derived<string>(params.courseId);
	let isLoading = $state(true);

	let lastData: ListAvailableTestsResponse = $state({
		instances: [],
		items: [],
		practise: [],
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
			`/api/v2/courses/${courseId}/tests/prepare`,
			{
				method: 'POST',
				body: {
					termId: item.termId,
					courseItemId: item.courseItemId,
				},
			},
		)
			.then((res) => {
				invalidate((url) => {
					return url.href.endsWith('/tests/available');
				});
				openInstance(res.instanceId);
			})
			.catch(() => {});
	};

	const openInstance = async (instanceId: number) => {
		window.open(
			resolve('/test/[instanceId]', {
				instanceId: String(instanceId),
			}),
			'_blank',
			'toolbar=no,menubar=no,scrollbars=no,resizable=yes,width=screen.width,height=screen.height',
		);
	};
</script>

{#snippet TableHeader()}
	<Table.Row>
		<Table.Head>{m.test_title_listing()}</Table.Head>
		<Table.Head>{m.term()}</Table.Head>
		<Table.Head>{m.attempts_left()}</Table.Head>
		<Table.Head>{m.term_active_range()}</Table.Head>
		<Table.Head>{m.actions()}</Table.Head>
	</Table.Row>
{/snippet}
{#snippet TableHeaderRunning()}
	<Table.Row>
		<Table.Head>{m.test_title_listing()}</Table.Head>
		<Table.Head>{m.term()}</Table.Head>
		<Table.Head>{m.test_instance_state()}</Table.Head>
		<Table.Head>{m.test_active_until()}</Table.Head>
		<Table.Head>{m.test_started_at()}</Table.Head>
		<Table.Head>Ends at</Table.Head>
		<Table.Head>{m.actions()}</Table.Head>
	</Table.Row>
{/snippet}
<div class="flex flex-col gap-8">
	{#if isLoading}
		<Pageloader></Pageloader>
	{:else}
		<div class="flex flex-col gap-4">
			<h2 class="text-xl">{m.tests_running()}</h2>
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
						{#each filtered as item (item.id)}
							<Table.Row
								class={item.state == TestInstanceStateEnum.ACTIVE
									? 'bg-green-200 hover:bg-green-100 dark:bg-green-800'
									: ';'}
							>
								<Table.Cell>{item.courseItemName}</Table.Cell>
								<Table.Cell>{item.termName}</Table.Cell>
								<Table.Cell>{m.test_instance_state_enum({ value: item.state })}</Table.Cell>
								<Table.Cell>
									{formatDateTime(item.startUntil, getLocale(), {
										dateStyle: 'short',
										timeStyle: 'short',
									})}
								</Table.Cell>
								<Table.Cell>
									{#if item.startedAt && new Date(item.startedAt).getTime() > 0}
										{formatDateTime(item.startedAt, getLocale(), {
											dateStyle: 'short',
											timeStyle: 'short',
										})}
									{/if}
								</Table.Cell>
								<Table.Cell>
									{#if item.endsAt && new Date(item.endsAt).getTime() > 0}
										{formatDateTime(item.endsAt, getLocale(), {
											dateStyle: 'short',
											timeStyle: 'short',
										})}
									{/if}
								</Table.Cell>
								<Table.Cell>
									<Button onclick={() => openInstance(item.id)}>
										{m.test_instance_continue()}
									</Button>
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
			<h2 class="text-xl">{m.tests_ready_to_start()}</h2>
			<Table.Root>
				<Table.Header class="bg-muted/50 border-t font-medium">
					{@render TableHeader()}
				</Table.Header>
				<Table.Body>
					{@const filtered = lastData.items}
					{#if filtered.length === 0}
						<Table.Row>
							<Table.Cell colspan={7}>{m.no_items_found()}</Table.Cell>
						</Table.Row>
					{:else}
						{#each filtered as item (item.courseItemId + item.termId)}
							<Table.Row class={item.canStart ? '' : 'opacity-50'}>
								<Table.Cell>{item.courseItemName}</Table.Cell>
								<Table.Cell>{item.termName}</Table.Cell>
								<Table.Cell>{item.triesLeft}</Table.Cell>
								<Table.Cell>
									<DateRange start={item.activeFrom} end={item.activeTo} showTime={true}
									></DateRange>
								</Table.Cell>
								<Table.Cell>
									<Button disabled={!item.canStart} onclick={() => startInstance(item)}
										>{m.test_instance_start()}</Button
									>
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
