<script lang="ts">
	import type { QuestionCheckedByDTO } from '$lib/api_types';
	import * as Tooltip from '$lib/components/ui/tooltip/index.js';
	import { m } from '$lib/paraglide/messages';
	import { getLocale } from '$lib/paraglide/runtime';
	import { displayUserName, formatDateTime } from '$lib/utils';

	let { users }: { users: QuestionCheckedByDTO[] } = $props();
	const showItems = 4;
</script>

<Tooltip.Provider>
	<Tooltip.Root>
		<Tooltip.Trigger class="w-full">
			<table>
				<tbody>
					{#each users.slice(0, showItems) as user (user.id)}
						<tr>
							<td class="pr-2">
								{displayUserName(user)}
							</td>
							<td>
								{formatDateTime(user.checkedAt, getLocale(), { dateStyle: 'short' })}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>

			{#if users.length > showItems}
				{m.and_num_more({
					number: users.length - showItems,
				})}
			{/if}
		</Tooltip.Trigger>
		<Tooltip.Content class="grid grid-cols-2">
			{#each users as user (user.id)}
				<p>
					{displayUserName(user)}
				</p>
				({formatDateTime(user.checkedAt, getLocale())})
			{/each}
		</Tooltip.Content>
	</Tooltip.Root>
</Tooltip.Provider>
