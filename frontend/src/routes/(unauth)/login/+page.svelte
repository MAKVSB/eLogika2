<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as Card from '$lib/components/ui/card';
	import Logo from '$lib/images/logo.svg';
	import * as Form from '$lib/components/ui/form';
	import { API } from '$lib/services/api.svelte';
	import { toast } from 'svelte-sonner';
	import { m } from '$lib/paraglide/messages';
	import { IdentityProviderEnum, type AuthRequest, type AuthResponse } from '$lib/api_types';
	import { onMount } from 'svelte';
	import { AuthRequestSchema } from '$lib/schemas';
	import { redirectAfterLogin } from '$lib/utils';
	import { getLocale } from '$lib/paraglide/runtime';
	import { getMaintenances } from '$lib/maintenance.svelte';

	const language = getLocale();

	const defaultFormData: AuthRequest = {
		provider: IdentityProviderEnum.INT,
		email: '',
		password: '',
	};
	let form = $state(Form.createForm(AuthRequestSchema, defaultFormData));

	async function handleSubmit(): Promise<void> {
		return API.login(form.fields)
			.then((res) => {
				if (res) {
					toast.success(m.toast_success_login());
					redirectAfterLogin();
				} else {
					toast.error('Login failed');
				}
			})
			.catch(() => {
				toast.error('Fatal error during login');
			});
	}

	async function handleSubmitProvider(provider: IdentityProviderEnum) {
		await API.request<AuthRequest, AuthResponse>(`/api/v2/auth/login`, {
			method: 'POST',
			body: {
				provider,
			},
		})
			.then((res) => {
				if (res.redirectUrl) {
					window.location.href = res.redirectUrl;
				}
			})
			.catch(() => {
				toast.error('Fatal error during login');
			});
	}

	let emailLoginOpen = $state(false);

	onMount(() => {
		toast.dismiss();
	});
</script>

{#snippet loginButtons()}{/snippet}

<div class="flex h-screen w-full flex-col justify-center gap-4 px-4">
	{#await getMaintenances() then maintenanceRecords}
		{#each maintenanceRecords as maintenanceRecord, i (i)}
			{#if new Date(maintenanceRecord.schedule.showStart).getTime() < new Date().getTime() && new Date(maintenanceRecord.schedule.end).getTime() > new Date().getTime()}
				<Card.Root
					class="mx-auto w-full max-w-md {maintenanceRecord.critical
						? 'bg-red-500 dark:bg-red-900'
						: 'bg-orange-500 dark:bg-orange-900'}"
				>
					<Card.Content>
						<Card.Title class="flex text-2xl">
							{#if language == 'en'}
								{maintenanceRecord.title_en}
							{:else}
								{maintenanceRecord.title_cs}
							{/if}
						</Card.Title>
						<p>
							{#if language == 'en'}
								{maintenanceRecord.description_en}
							{:else}
								{maintenanceRecord.description_cs}
							{/if}
						</p>
						{#if maintenanceRecord.critical}
							<p>
								<b>{m.date_range_from()}</b>
								{new Date(maintenanceRecord.schedule.start).toLocaleString(language)}
							</p>
							<p>
								<b>{m.date_range_to()}</b>
								{new Date(maintenanceRecord.schedule.end).toLocaleString(language)}
							</p>
						{/if}
					</Card.Content>
				</Card.Root>
			{/if}
		{/each}
	{/await}

	<Card.Root class="mx-auto w-full max-w-md">
		<Card.Header>
			<Card.Title class="flex text-2xl">
				<img src={Logo} alt="eLogika logo" class="me-3 h-8" />
				<span
					class="self-center text-xl font-semibold whitespace-nowrap sm:text-2xl dark:text-white"
				>
					eLogika
				</span>
			</Card.Title>
		</Card.Header>
		<Card.Content>
			<Form.Root
				bind:form
				onsubmit={handleSubmit}
				additionalButtons={loginButtons}
				hideDefaultbutton={true}
			>
				<Button
					class="w-full"
					onclick={() => {
						handleSubmitProvider(IdentityProviderEnum.VSB);
					}}>{m.login_button_sso()}</Button
				>
				<hr class="my-2" />
				<div class="grid gap-4">
					{#if !emailLoginOpen}
						<Button variant="outline" onclick={() => (emailLoginOpen = !emailLoginOpen)}>
							Přihlásit emailem a heslem
						</Button>
					{:else}
						<Form.TextInput
							title={m.user_email()}
							name="email"
							id="email"
							type="email"
							placeholder="email@domain.cz"
							required={!form.schema.shape.email.isOptional() &&
								!form.schema.shape.email.isNullable()}
							bind:value={form.fields.email!}
							error={form.errors.email}
						></Form.TextInput>
						<Form.TextInput
							title={m.user_password()}
							name="password"
							id="password"
							type="password"
							required={!form.schema.shape.password.isOptional() &&
								!form.schema.shape.password.isNullable()}
							bind:value={form.fields.password!}
							error={form.errors.password}
						></Form.TextInput>
						<Form.Button
							variant="outline"
							text="Login"
							textSubmiting="Logging in"
							isSubmitting={form.isSubmitting}
						></Form.Button>
					{/if}
				</div>
			</Form.Root>
		</Card.Content>
	</Card.Root>
</div>
