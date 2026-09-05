<script lang="ts">
	import { API } from '$lib/services/api.svelte';
	import { page } from '$app/state';
	import * as Form from '$lib/components/ui/form';
	import { goto } from '$app/navigation';
	import Pageloader from '$lib/components/ui/loader/pageloader.svelte';
	import { m } from '$lib/paraglide/messages';
	import {
		IdentityProviderEnum,
		NotificationEventEnum,
		UserTypeEnum,
		type UserDTO,
		type UserGetByIdResponse,
		type UserInsertRequest,
		type UserInsertResponse,
		type UserUpdateRequest,
		type UserUpdateResponse
	} from '$lib/api_types';
	import { enumToOptions } from '$lib/utils';
	import GlobalState from '$lib/shared.svelte';
	import { UserUpdateRequestSchema } from '$lib/schemas.js';
	import PasswordChange from '$lib/components/user/passwordChange.svelte';
	import z from 'zod/v4';

	let { data } = $props();

	$effect(() => {
		if (data.user) {
			data.user.then((data) => setResult(data)).catch(() => {});
		} else {
			form.fields = defaultFormData;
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
			push: Object.values(NotificationEventEnum)
		},
		type: UserTypeEnum.NORMAL,
		identityProvider: IdentityProviderEnum.INT,
		courses: [],
		apiTokens: [],
		SSOPaired: false
	};
	let form = $state(
		Form.createForm(
			UserUpdateRequestSchema.extend({
				SSOPaired: z.boolean()
			}),
			defaultFormData
		)
	);

	function setResult(res: UserGetByIdResponse | UserInsertResponse | UserUpdateResponse) {
		form.fields = res.data;
		console.log('Transfering 34');
		goto(String(res.data.id), {
			replaceState: true
		});
	}

	async function handleSubmit(): Promise<any> {
		let request;
		if (data.creating) {
			request = API.request<UserInsertRequest, UserInsertResponse>(`/api/v2/users`, {
				method: 'POST',
				body: form.fields
			});
		} else {
			request = API.request<UserUpdateRequest, UserUpdateResponse>(
				`/api/v2/users/${page.params.id}`,
				{
					method: 'PUT',
					body: form.fields
				}
			);
		}

		return request.then((res) => setResult(res));
	}
</script>

<div class="flex flex-col gap-8">
	{#await data.user}
		<Pageloader></Pageloader>
	{:then staticResourceData}
		<div>
			<div class="flex flex-row justify-between">
				<h1 class="text-2xl">
					{m.management_user({ single: 'true' })}:
					<b>
						{staticResourceData?.data?.username ?? m.management_user_new()}
					</b>
				</h1>
			</div>
			<Form.Root bind:form onsubmit={handleSubmit} isCreating={data.creating}>
				<div class="flex flex-col gap-4 p-2">
					<div class="grid grid-cols-4 gap-4">
						<Form.TextInput
							title={m.user_email()}
							name="email"
							id="email"
							type="email"
							class="col-span-3"
							bind:value={form.fields.email}
							error={form.errors.email}
							tooltip={m.user_email_tooltip()}
						></Form.TextInput>
						<Form.Checkbox
							title={m.user_sso_status()}
							name="active"
							id="active"
							class="col-span-1"
							disabled
							wide
							bind:value={form.fields.SSOPaired}
							error={form.errors.SSOPaired}
						></Form.Checkbox>
						<Form.TextInput
							title={m.user_username()}
							name="username"
							id="username"
							type="text"
							class={GlobalState.loggedUser?.type == UserTypeEnum.ADMIN
								? 'col-span-2'
								: 'col-span-4'}
							bind:value={form.fields.username}
							error={form.errors.username}
							tooltip={m.user_username_tooltip()}
						></Form.TextInput>
						{#if GlobalState.loggedUser?.type == UserTypeEnum.ADMIN}
							<Form.SingleSelect
								title={m.user_type()}
								name="type"
								id="type"
								class="col-span-2"
								options={enumToOptions(UserTypeEnum, m.user_type_enum)}
								error={form.errors.type}
								bind:value={form.fields.type}
							></Form.SingleSelect>
						{/if}
					</div>
					<div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
						<Form.TextInput
							title={m.user_degree_before()}
							name="degreeBefore"
							id="degreeBefore"
							type="text"
							bind:value={form.fields.degreeBefore}
							error={form.errors.degreeBefore}
							class="order-3 lg:order-1"
						></Form.TextInput>
						<Form.TextInput
							title={m.user_first_name()}
							name="firstName"
							id="firstName"
							type="text"
							class="order-1 lg:order-2"
							bind:value={form.fields.firstName}
							error={form.errors.firstName}
						></Form.TextInput>
						<Form.TextInput
							title={m.user_family_name()}
							name="familyName"
							id="familyName"
							type="text"
							class="order-2 lg:order-3"
							bind:value={form.fields.familyName}
							error={form.errors.familyName}
						></Form.TextInput>
						<Form.TextInput
							title={m.user_degree_after()}
							name="degreeAfter"
							id="degreeAfter"
							type="text"
							class="order-4 lg:order-4"
							bind:value={form.fields.degreeAfter}
							error={form.errors.degreeAfter}
						></Form.TextInput>
					</div>
					<div class="grid grid-cols-1 gap-4">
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
				</div>
			</Form.Root>
		</div>
		{#if staticResourceData}
			<PasswordChange {...staticResourceData.data}></PasswordChange>
		{/if}
	{/await}
</div>
