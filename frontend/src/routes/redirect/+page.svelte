<script lang="ts">
	import GlobalState from '$lib/shared.svelte';
	import { goto } from '$app/navigation';
	import { base } from '$app/paths';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { NotificationEventEnum } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { redirectToLogin } from '$lib/utils';

	onMount(() => {
		if (GlobalState.loggedUser !== null && GlobalState.loggedUser !== undefined) {
			const notificationType = page.url.searchParams.get('type') as NotificationEventEnum;

			const courseId = page.url.searchParams.get('courseId');
			const courseItemId = page.url.searchParams.get('courseItemId');
			const testId = page.url.searchParams.get('testId');
			const testInstanceId = page.url.searchParams.get('testInstanceId');

			switch (notificationType) {
				case 'GRADE_CHANGED':
					switch (GlobalState.activeRole) {
						case 'ADMIN':
						case 'GARANT':
						case 'TUTOR':
							break;
						case 'STUDENT':
							goto(base + `/app/${courseId}/student/results`);
							break;
					}
					break;
				case 'RECOGNIZER_REPORT':
					switch (GlobalState.activeRole) {
						case 'ADMIN':
						case 'GARANT':
						case 'TUTOR':
							goto(
								base +
									`/app/${courseId}/tutor/courseitems/${courseItemId}/tests/${testId}/instances/${testInstanceId}`
							);
							break;
						case 'STUDENT':
							goto(base + `/app/${courseId}/student/tests/${testInstanceId}`);
							break;
					}
					break;
			}
		} else {
			redirectToLogin();
		}
	});
</script>

{m.redirecting_please_wait()}
