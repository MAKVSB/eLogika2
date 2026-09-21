<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import * as Form from '$lib/components/ui/form';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { m } from '$lib/paraglide/messages';
	import {
		CourseUserRoleEnum,
		IdentityProviderEnum,
		NotificationEventEnum,
		UserTypeEnum,
		type UserDTO,
		type UserGetByIdResponse,
		type UserInsertResponse,
		type UserUpdateRequest,
		type UserUpdateResponse,
	} from '$lib/api_types';
	import GlobalState from '$lib/shared.svelte';
	import { UserUpdateRequestSchema } from '$lib/schemas.js';
	import PasswordChange from '$lib/components/user/passwordChange.svelte';
	import Tokens from './tokens/Tokens.svelte';
	import { enumToOptions } from '$lib/utils';

	let { data } = $props();

	$effect(() => {
		if (data.userData) {
			data.userData.then((data) => setResult(data)).catch(() => {});
		} else {
			form.fields = defaultFormData;
			canEdit = false;
		}
	});

	const defaultFormData: UserDTO = {
		id: 0,
		version: 0,
		degreeBefore: '',
		firstName: '',
		familyName: '',
		degreeAfter: '',
		username: '',
		email: '',
		notification: {
			discord: Object.values(NotificationEventEnum),
			discordId: '',
			email: Object.values(NotificationEventEnum),
			push: Object.values(NotificationEventEnum),
		},
		type: UserTypeEnum.NORMAL,
		identityProvider: IdentityProviderEnum.INT,
		courses: [],
		apiTokens: [],
	};
	let form = $state(Form.createForm(UserUpdateRequestSchema, defaultFormData));

	function setResult(res: UserGetByIdResponse | UserInsertResponse | UserUpdateResponse) {
		form.fields = res.data;
		canEdit =
			res.data.identityProvider == 'INT' || GlobalState.activeRole == CourseUserRoleEnum.ADMIN;
	}

	async function handleSubmit(): Promise<void> {
		let request = API.request<UserUpdateRequest, UserUpdateResponse>(`/api/v2/users/self`, {
			method: 'PUT',
			body: form.fields,
		});

		return request.then((res) => setResult(res));
	}

	let canEdit = $state(false);
</script>

<div class="flex flex-col gap-8">
	{#await data.userData}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<div>
			<div class="flex flex-row justify-between">
				<h1 class="text-2xl">
					User settings:
					<b>
						{staticResourceData?.data?.username ?? 'New user'}
					</b>
				</h1>
			</div>
			<Form.Root bind:form onsubmit={handleSubmit} isCreating={false}>
				<div class="flex flex-col gap-4 p-2">
					<div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
						<Form.TextInput
							title={m.user_degree_before()}
							name="degreeBefore"
							id="degreeBefore"
							type="text"
							class="order-3 lg:order-1"
							bind:value={form.fields.degreeBefore}
							error={form.errors.degreeBefore}
							disabled={!canEdit}
						></Form.TextInput>
						<Form.TextInput
							title={m.user_first_name()}
							name="firstName"
							id="firstName"
							type="text"
							class="order-1 lg:order-2"
							bind:value={form.fields.firstName}
							error={form.errors.firstName}
							disabled={!canEdit}
						></Form.TextInput>
						<Form.TextInput
							title={m.user_family_name()}
							name="familyName"
							id="familyName"
							type="text"
							class="order-2 lg:order-3"
							bind:value={form.fields.familyName}
							error={form.errors.familyName}
							disabled={!canEdit}
						></Form.TextInput>
						<Form.TextInput
							title={m.user_degree_after()}
							name="degreeAfter"
							id="degreeAfter"
							type="text"
							class="order-4 lg:order-4"
							bind:value={form.fields.degreeAfter}
							error={form.errors.degreeAfter}
							disabled={!canEdit}
						></Form.TextInput>
					</div>
					<div class="grid grid-cols-3 gap-4">
						<Form.TextInput
							title={m.user_username()}
							name="username"
							id="username"
							type="text"
							bind:value={form.fields.username}
							error={form.errors.username}
							disabled={!canEdit}
						></Form.TextInput>
						<Form.TextInput
							title={m.user_email()}
							name="email"
							id="email"
							type="email"
							class="col-span-2"
							bind:value={form.fields.email}
							error={form.errors.email}
							disabled={!canEdit}
						></Form.TextInput>
					</div>
				</div>
				<div class="flex flex-col gap-4 p-2">
					{#if form.fields.notification}
						{@const notifyErr = (form.errors.notification ?? {}) as Form.ErrorObject}
						<div class="grid grid-cols-1 gap-4">
							<h3 class="text-xl">{m.user_settings_notifications()}:</h3>
							<h4 class="text-lg">{m.notification_provider_email()}:</h4>
							<div class="flex flex-col gap-4 px-4">
								<Form.MultiSelect
									title={m.notification_settings_event()}
									id="notification_event"
									name="notification_event"
									wide={true}
									bind:value={form.fields.notification.email}
									error={notifyErr.email}
									options={enumToOptions(NotificationEventEnum, m.notification_event_enum)}
								></Form.MultiSelect>
							</div>
							<h4 class="text-lg">{m.notification_provider_push()}:</h4>
							<div class="flex flex-col gap-4 px-4">
								<Form.MultiSelect
									title={m.notification_settings_event()}
									id="notification_event"
									name="notification_event"
									class="col-span-2"
									wide={true}
									bind:value={form.fields.notification.push}
									error={notifyErr.push}
									options={enumToOptions(NotificationEventEnum, m.notification_event_enum)}
								></Form.MultiSelect>
							</div>
							<!-- <h4 class="text-lg">{m.notification_provider_discord()}:</h4>
							<div class="flex flex-col gap-4 px-4">
								<Form.MultiSelect
									title={m.notification_settings_event()}
									id="notification_event"
									name="notification_event"
									class="col-span-2"
									wide={true}
									bind:value={form.fields.notification.discord}
									error={notifyErr.discord}
									options={enumToOptions(NotificationEventEnum, m.notification_event_enum)}
								></Form.MultiSelect>
								<Form.TextInput
									title="Discord user id"
									name="discord-userid"
									id="discord-userid"
									type="number"
									class="col-span-3"
									bind:value={form.fields.notification.discordId}
									error={((form.errors.notification as ErrorObject)?.Discord as ErrorObject)
										?.UserID as ErrorObject}
								></Form.TextInput>
							</div> -->
						</div>
					{/if}
				</div>
			</Form.Root>
			<div class="flex flex-col gap-4 p-2">
				<Tokens tokens={staticResourceData?.data.apiTokens}></Tokens>
			</div>
		</div>
		<PasswordChange {...staticResourceData.data}></PasswordChange>
	{/await}
</div>
