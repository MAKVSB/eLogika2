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
	import { parseAbsolute, toZoned, type DateValue } from '@internationalized/date';
	import DateRangeField from '$lib/components/ui/date-range-field/date-range-field.svelte';
	import { Label } from '$lib/components/ui/label';
	import type { DateRange } from 'bits-ui';
	import { APP_TIMEZONE } from '$lib/utils';

	let { data, params } = $props();

	const locale = getLocale();

	// Helper state for the bits-ui date range field (ISO strings live in the form).
	// The field hands back whichever DateValue flavour its placeholder has, so this is not
	// narrowed to ZonedDateTime - see toAbsolute below.
	let timeRange: { start?: DateValue; end?: DateValue } = $state({});
	// When true, the announcement is not limited by time (both bounds are sent as null)
	let noTimeLimit = $state(true);

	// Keep the form fields in sync when the "no time limit" toggle changes
	$effect(() => {
		noTimeLimit;
		timeRangeChanged();
	});

	// Only ZonedDateTime carries toAbsoluteString. An announcement loaded from the server gets
	// parsed into one, but a field that starts empty is seeded from bits-ui's own placeholder,
	// which is a plain CalendarDateTime - so a brand new time range would blow up on it.
	// Pinning to APP_TIMEZONE first covers both: either way the tutor typed wall-clock school time.
	function toAbsolute(value?: DateValue): string | null {
		return value ? toZoned(value, APP_TIMEZONE).toAbsoluteString() : null;
	}

	// Writes the two request fields from the picker. The short-circuit matters twice over: with
	// the box ticked, timeRange is never read, so it stays out of the effect's dependencies, and
	// the picker keeps its contents, so ticking the box and unticking it again no longer throws
	// away what was already typed.
	function timeRangeChanged() {
		form.fields.timeFrom = noTimeLimit ? null : toAbsolute(timeRange.start);
		form.fields.timeTo = noTimeLimit ? null : toAbsolute(timeRange.end);
	}

	// Checked against the picker rather than form.fields: bits-ui only commits a bound once every
	// segment is filled, so a bound that exists is by definition a complete date including time,
	// and a half-typed one reads as missing instead of silently saving as "no limit".
	//
	// The range field keeps both bounds or neither - leaving one side incomplete wipes the pair -
	// so an incomplete entry is a single problem and gets a single message, reported on timeFrom.
	function addedValidation(): Form.ErrorObject {
		const errors: Form.ErrorObject = {};

		if (noTimeLimit) {
			return errors;
		}

		if (!timeRange.start || !timeRange.end) {
			errors.timeFrom = m.announcement_time_range_required();
			return errors;
		}

		const start = toZoned(timeRange.start, APP_TIMEZONE);
		const end = toZoned(timeRange.end, APP_TIMEZONE);
		if (start.compare(end) > 0) {
			errors.timeFrom = m.announcement_time_range_order();
		}

		return errors;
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
			form.fields = defaultFormData();
			setTimeRangeFromData(null, null);
			isLoaded = true;
		}
	});

	// A fresh object every time: assigning one shared literal to form.fields aliased it, so
	// whatever was typed into one new announcement leaked into the next one.
	function defaultFormData() {
		return {
			id: 0,
			version: 1,
			title: '',
			content: structuredClone(TipTapDefaultContent),
			color: 'red',
			active: true,
			filesToken: '',
			timeFrom: null as StringDate | null,
			timeTo: null as StringDate | null,
		};
	}
	let form = $state(Form.createForm(AnnouncementInsertRequestSchema, defaultFormData() as never));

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
		<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating} {addedValidation}>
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
