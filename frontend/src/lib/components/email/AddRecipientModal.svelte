<script lang="ts">
	import {
		CourseUserRoleEnum,
		type EmailCreatorResponse,
		type EmailRecipientDTO,
	} from '$lib/api_types';
	import Button from '$lib/components/ui/button/button.svelte';
	import * as Dialog from '$lib/components/ui/dialog';
	import * as Form from '$lib/components/ui/form';
	import Loader from '$lib/components/ui/loader/loader.svelte';
	import * as Table from '$lib/components/ui/table';
	import { m } from '$lib/paraglide/messages';
	import { API } from '$lib/services/api.svelte';
	import { displayUserName, enumToOptions } from '$lib/utils';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';

	let {
		isOpen = $bindable(false),
		courseId,
		role,
		addRecipients,
		recipientFetchFunc,
	}: {
		isOpen: boolean;
		courseId?: number;
		role?: CourseUserRoleEnum;
		addRecipients?: (recipients: EmailRecipientDTO[]) => boolean;
		recipientFetchFunc: (
			entityType: EntityTypeEnum,
			courseId?: number,
			classId?: number,
			userLogin?: string,
		) => Promise<EmailRecipientDTO[]>;
	} = $props();

	enum EntityTypeEnum {
		USER = 'USER',
		CLASS = 'CLASS',
		COURSE = 'COURSE',
	}
	let entityType = $state(EntityTypeEnum.USER);
	let classId = $state<number | undefined>(undefined);
	let userLogin = $state<string>('');

	onMount(() => {
		fetchCreatorData();
	});

	let courseOptions: Form.SelectOptions = $state([]);
	let classOptions: Form.SelectOptions = $state([]);

	let creatorLoading = $state(true);
	async function fetchCreatorData() {
		creatorLoading = true;
		const [clo, coo] = await fetchCreatorDataInner();
		classOptions = clo;
		if (coo.length >= 1) {
			courseOptions = coo;
		}
		creatorLoading = false;
	}
	async function fetchCreatorDataInner() {
		if (role == CourseUserRoleEnum.ADMIN && (courseId == null || courseId == undefined)) {
			return await API.request<null, EmailCreatorResponse>('/api/v2/emails/0/creator', {
				method: 'GET',
			})
				.then((res) => {
					let coo: Form.SelectOption[] = [];
					if (res.courses) {
						coo = res.courses.map((course): Form.SelectOption => {
							return {
								value: course.id,
								display: course.name,
								enabled: true,
							};
						});
					}
					return [[], coo];
				})
				.catch(() => {
					return [[], []];
				});
		} else {
			return await API.request<null, EmailCreatorResponse>(
				'/api/v2/emails/' + courseId + '/creator',
				{
					method: 'GET',
				},
			)
				.then((res) => {
					let clo: Form.SelectOption[] = [];
					let coo: Form.SelectOption[] = [];
					if (res.classes) {
						clo = res.classes.map((c): Form.SelectOption => {
							return {
								value: c.id,
								display: c.name,
								enabled: true,
							};
						});
					}
					if (res.courses) {
						coo = res.courses.map((c): Form.SelectOption => {
							return {
								value: c.id,
								display: c.name,
								enabled: true,
							};
						});
					}
					return [clo, coo];
				})
				.catch(() => {
					toast.error('Failed to load editor data');
					return [[], []];
				});
		}
	}

	let recipientsLoading = $state(false);
	let recipients = $state<EmailRecipientDTO[]>([]);
	async function fetchRecipientData() {
		recipientsLoading = true;
		recipients = await recipientFetchFunc(entityType, courseId, classId, userLogin);
		recipientsLoading = false;
	}

	async function fetchAndCallback() {
		const res = await recipientFetchFunc(entityType, courseId, classId, userLogin);
		if (addRecipients) {
			if (addRecipients(res)) {
				toast.success(m.toast_success_recipientadd());
			}
		}
	}
</script>

<Dialog.Root bind:open={isOpen}>
	<Dialog.Content class="max-h-full w-300 overflow-scroll sm:max-h-[90%] sm:max-w-[90%]">
		<Dialog.Header>
			<Dialog.Title>{m.email_recipient_modal_title()}</Dialog.Title>
		</Dialog.Header>

		<div class="grid grid-cols-12 gap-4">
			<div class="col-span-12 flex flex-col gap-4 lg:col-span-8">
				{#if creatorLoading}
					<Loader></Loader>
				{:else}
					<Form.SingleSelect
						title={m.email_recipient_modal_entitytype()}
						bind:value={entityType}
						name="entityType"
						id="entityType"
						options={enumToOptions(EntityTypeEnum, m.recipient_entity_type_enum)}
						onchange={fetchCreatorData}
						error=""
					></Form.SingleSelect>

					{#if entityType == EntityTypeEnum.COURSE}
						<Form.SingleSelect
							title={m.email_modal_select_course()}
							bind:value={courseId}
							name="courseId"
							id="courseId"
							options={courseOptions}
							onchange={fetchCreatorData}
							disabled={courseOptions.length == 1}
							error=""
						></Form.SingleSelect>
					{:else if entityType == EntityTypeEnum.CLASS}
						<Form.SingleSelect
							title={m.email_modal_select_course()}
							placeholder={m.filter_questiontype()}
							bind:value={courseId}
							name="courseId"
							id="courseId"
							options={courseOptions}
							onchange={fetchCreatorData}
							disabled={courseOptions.length == 1}
							error=""
						></Form.SingleSelect>

						<Form.SingleSelect
							title={m.email_modal_select_class()}
							placeholder={m.filter_questiontype()}
							bind:value={classId}
							name="questioclassIdnType"
							id="classId"
							options={classOptions}
							onchange={fetchCreatorData}
							error=""
						></Form.SingleSelect>
					{:else if entityType == EntityTypeEnum.USER}
						<Form.TextInput
							title={m.email_modal_username()}
							placeholder={m.filter_questiontype()}
							bind:value={userLogin}
							name="userLogin"
							id="userLogin"
							error=""
						></Form.TextInput>
					{:else}
						Invalid recipient type
					{/if}

					<div class="mx-auto flex gap-4">
						<Button onclick={fetchRecipientData} variant="outline">{m.email_modal_search()}</Button>
						<Button onclick={fetchAndCallback}>{m.email_modal_add()}</Button>
						<Button
							onclick={() => {
								fetchAndCallback();
								isOpen = false;
							}}>{m.email_modal_add_close()}</Button
						>
					</div>
				{/if}
			</div>
			<div class="col-span-12 flex flex-col gap-4 lg:col-span-4">
				{#if recipientsLoading}
					<Loader></Loader>
				{:else}
					<Table.Root>
						<Table.Header>
							<Table.Row>
								<Table.Cell>{m.user_username()}</Table.Cell>
								<Table.Cell>{m.user_full_name()}</Table.Cell>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each recipients as recipient (recipient.id)}
								<Table.Row>
									<Table.Cell>
										<p>
											{recipient.recipient.username}
										</p>
									</Table.Cell>
									<Table.Cell>
										<p>
											{displayUserName(recipient.recipient, true)}
										</p>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				{/if}
			</div>
		</div>
	</Dialog.Content>
</Dialog.Root>
