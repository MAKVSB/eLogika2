<script lang="ts">
	import { authStore, courseStore } from '$lib/stores';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { NotificationEventEnum } from '$lib/api_types';
	import { m } from '$lib/paraglide/messages';
	import { redirectToLogin } from '$lib/utils';

	onMount(() => {
		if (authStore.loggedUser !== null && authStore.loggedUser !== undefined) {
			const notificationType = page.url.searchParams.get('type') as NotificationEventEnum;

			const courseId = page.url.searchParams.get('courseId');
			const courseItemId = page.url.searchParams.get('courseItemId');
			const testId = page.url.searchParams.get('testId');
			const testInstanceId = page.url.searchParams.get('testInstanceId');

			switch (notificationType) {
				case 'GRADE_CHANGED':
					switch (courseStore.activeRole) {
						case 'ADMIN':
						case 'GARANT':
						case 'TUTOR':
							break;
						case 'STUDENT':
							goto(resolve(`/app/[courseId]/student/results`, { courseId: String(courseId) }));
							break;
					}
					break;
				case 'RECOGNIZER_REPORT':
					switch (courseStore.activeRole) {
						case 'ADMIN':
						case 'GARANT':
						case 'TUTOR':
							goto(
								resolve(
									`/app/[courseId]/tutor/courseitems/[itemId]/tests/[testId]/instances/[instanceId]`,
									{
										courseId: String(courseId),
										itemId: String(courseItemId),
										testId: String(testId),
										instanceId: String(testInstanceId),
									},
								),
							);
							break;
						case 'STUDENT':
							goto(
								resolve(`/app/[courseId]/student/tests/[instanceId]`, {
									courseId: String(courseId),
									instanceId: String(testInstanceId),
								}),
							);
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
