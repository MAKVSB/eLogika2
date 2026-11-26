<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import {
		type AnnouncementInsertRequest,
		type AnnouncementUpdateRequest,
		type AnnouncementGetByIdResponse,
		type AnnouncementInsertResponse,
		type AnnouncementUpdateResponse,
		type StringDate,
	} from '$lib/api_types';
	import { TipTapDefaultContent } from '$lib/constants';
	import { m } from '$lib/paraglide/messages';
	import { AnnouncementInsertRequestSchema } from '$lib/schemas';
	import { ColorOptions } from '$lib/components/ui/announcements/index.js';
	import { getLocale } from '$lib/paraglide/runtime';
	import { parseAbsolute, type ZonedDateTime } from '@internationalized/date';
	import DateRangeField from '$lib/components/ui/date-range-field/date-range-field.svelte';
	import { Label } from '$lib/components/ui/label';
	import type { DateRange } from 'bits-ui';
	import { APP_TIMEZONE } from '$lib/utils';

	let { data, params } = $props();

	const locale = getLocale();

	// Helper state for the bits-ui date range field (ISO strings live in the form)
	let timeRange: { start?: ZonedDateTime; end?: ZonedDateTime } = $state({});
	// When true, the announcement is not limited by time (both bounds are sent as null)
	let noTimeLimit = $state(true);

	// Keep the form fields in sync when the "no time limit" toggle changes
	$effect(() => {
		noTimeLimit;
		timeRangeChanged();
	});

	function timeRangeChanged() {
		if (noTimeLimit) {
			timeRange = {};
			form.fields.timeFrom = null;
			form.fields.timeTo = null;
			return;
		}
		form.fields.timeFrom = timeRange.start ? timeRange.start.toAbsoluteString() : null;
		form.fields.timeTo = timeRange.end ? timeRange.end.toAbsoluteString() : null;
	}

	function setTimeRangeFromData(timeFrom?: StringDate | null, timeTo?: StringDate | null) {
		noTimeLimit = !timeFrom && !timeTo;
		timeRange = {
			start: timeFrom ? parseAbsolute(String(timeFrom), APP_TIMEZONE) : undefined,
			end: timeTo ? parseAbsolute(String(timeTo), APP_TIMEZONE) : undefined,
		};
	}

	let isLoaded = $state(false);

	$effect(() => {
		if (data.ticket) {
			data.ticket
				.then((data) => setResult(data))
				.catch((err) => {
					console.error(err);
					toast.error('Failed to load announcement');
				});
		} else {
			form.fields = defaultFormData;
			setTimeRangeFromData(null, null);
			isLoaded = true;
		}
	});

	const defaultFormData = {
		id: 0,
		version: 1,
		title: '',
		content: TipTapDefaultContent,
		color: 'red',
		active: true,
		filesToken: '',
		timeFrom: null as StringDate | null,
		timeTo: null as StringDate | null,
	};
	let form = $state(Form.createForm(AnnouncementInsertRequestSchema, defaultFormData as never));

	function setResult(
		res: AnnouncementGetByIdResponse | AnnouncementInsertResponse | AnnouncementUpdateResponse,
	): void {
		form.fields = {
			...res.data,
			timeFrom: res.data.timeFrom ?? null,
			timeTo: res.data.timeTo ?? null,
		};
		setTimeRangeFromData(res.data.timeFrom, res.data.timeTo);
		isLoaded = true;
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(String(res.data.id), {
			replaceState: true,
		});
	}

	async function handleSubmit() {
		timeRangeChanged();

		// Time range fields are nullable in the form, the request DTO uses optional fields
		const body = form.fields as AnnouncementInsertRequest & AnnouncementUpdateRequest;

		let request;
		if (data.creating) {
			request = API.request<AnnouncementInsertRequest, AnnouncementInsertResponse>(
				`/api/v2/courses/0/announcements`,
				{
					method: 'POST',
					body,
				},
			);
		} else {
			request = API.request<AnnouncementUpdateRequest, AnnouncementUpdateResponse>(
				`/api/v2/courses/0/announcements/${params.id}`,
				{
					method: 'PUT',
					body,
				},
			);
		}

		await request
			.then((res) => {
				setResult(res);
				toast.success(m.toast_success_saved());
			})
			.catch(() => {});
	}
</script>

{#await data.ticket}
	<Pageloader></Pageloader>
{:then staticResourceData}
	{#if isLoaded}
		<div class="flex flex-row justify-between">
			<h1 class="mb-8 text-2xl">
				Announcement:
				<b>
					{staticResourceData?.data?.title ?? 'New announcement'}
				</b>
			</h1>
		</div>
		<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating}>
			<div class="grid grid-cols-12 gap-4">
				<Form.TextInput
					title={m.announcement_title()}
					name="title"
					id="title"
					type="text"
					class="col-span-12 sm:col-span-8"
					bind:value={form.fields.title}
					error={form.errors.title}
				></Form.TextInput>
				<Form.SingleSelect
					title={m.announcement_color()}
					name="color"
					id="color"
					class="col-span-12 sm:col-span-2"
					bind:value={form.fields.color}
					options={ColorOptions}
					error={form.errors.color}
				></Form.SingleSelect>
				<Form.Checkbox
					title={m.announcement_active()}
					name="active"
					id="active"
					class="col-span-12 sm:col-span-2"
					wide
					bind:value={form.fields.active}
					error={form.errors.active}
				></Form.Checkbox>
				<div class="col-span-12 flex flex-col gap-2">
					<Label for="timeRange">{m.announcement_time_range()}</Label>
					<DateRangeField
						bind:value={timeRange as DateRange}
						{locale}
						granularity="minute"
						disabled={noTimeLimit}
						onValueChange={timeRangeChanged}
					></DateRangeField>
					<Form.Checkbox
						title={m.announcement_no_time_limit()}
						name="noTimeLimit"
						id="noTimeLimit"
						inline
						bind:value={noTimeLimit}
						error=""
					></Form.Checkbox>
					{#if form.errors.timeFrom}
						<p class="text-sm text-red-500">{form.errors.timeFrom}</p>
					{/if}
					{#if form.errors.timeTo}
						<p class="text-sm text-red-500">{form.errors.timeTo}</p>
					{/if}
				</div>
				<Form.Tiptap
					title={m.announcement_content()}
					name="content"
					id="content"
					class="col-span-12"
					bind:value={form.fields.content}
					error={form.errors.content}
					enableFileUpload
					enableFileLink
					filesToken={staticResourceData?.data.filesToken ?? ''}
				></Form.Tiptap>
			</div>
		</Form.Root>
	{/if}
{/await}
