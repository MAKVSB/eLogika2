<script lang="ts" module>
	import UsersIcon from '@lucide/svelte/icons/users';
	import QuestionIcon from '@lucide/svelte/icons/file-question';
	import PenLineIcon from '@lucide/svelte/icons/pen-line';
	import NotebookPenIcon from '@lucide/svelte/icons/notebook-pen';
	import CalendarIcon from '@lucide/svelte/icons/calendar-check';
	import QrCodeIcon from '@lucide/svelte/icons/qr-code';
	import GalleryVerticalEndIcon from '@lucide/svelte/icons/gallery-vertical-end';
	import MailOpenIcon from '@lucide/svelte/icons/mail-open';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import AudioWaveformIcon from '@lucide/svelte/icons/audio-waveform';
	import LifeBuoyIcon from '@lucide/svelte/icons/life-buoy';
	import TemplateIcon from '@lucide/svelte/icons/layout-template';
	import TagsIcon from '@lucide/svelte/icons/tags';
	import BookIcon from '@lucide/svelte/icons/book';
	import SplitIcon from '@lucide/svelte/icons/split';
	import { authStore, courseStore } from '$lib/stores';
	import { asset, resolve } from '$app/paths';

	let menuTree: (SidebarCategory | SidebarFlex)[] = $derived.by(() => {
		const courseId = String(courseStore.activeCourse?.id);
		const chapterId = String(courseStore.activeCourse?.chapterId);

		return [
			{
				name: m.menu_administrator(),
				type: MenuTreeType.CATEGORY,
				items: [
					{
						title: m.menu_administrator_courses(),
						url: resolve('/app/admin/courses'),
						icon: GalleryVerticalEndIcon,
					},
					{
						title: m.menu_administrator_users(),
						url: resolve('/app/admin/users'),
						icon: UsersIcon,
					},
					{
						title: m.menu_tutor_announcements(),
						url: resolve('/app/admin/announcements'),
						icon: GalleryVerticalEndIcon,
					},
					{
						title: m.menu_tutor_emails(),
						url: resolve('/app/admin/emails'),
						icon: MailOpenIcon,
					},
					{
						title: m.menu_tutor_maintenance(),
						url: resolve('/app/admin/maintenance'),
						icon: SettingsIcon,
					},
				],
				requiredRoles: [CourseUserRoleEnum.ADMIN],
				noCourse: true,
			},
			{
				name: m.menu_course(),
				type: MenuTreeType.CATEGORY,
				items: [
					{
						title: m.menu_tutor_course(),
						url: resolve('/app/[courseId]/tutor/course', { courseId }),
						icon: GalleryVerticalEndIcon,
					},
					{
						title: m.menu_tutor_courseitems(),
						url: resolve('/app/[courseId]/tutor/courseitems', { courseId }),
						icon: GalleryVerticalEndIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_classes(),
						url: resolve('/app/[courseId]/tutor/classes', { courseId }),
						icon: UsersIcon,
					},
					{
						title: m.menu_tutor_users(),
						url: resolve('/app/[courseId]/tutor/users', { courseId }),
						icon: UsersIcon,
					},
					{
						title: m.menu_tutor_questions(),
						url: resolve('/app/[courseId]/tutor/questions', { courseId }),
						icon: QuestionIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_chapters(),
						url: resolve('/app/[courseId]/tutor/chapters/[id]', { courseId, id: chapterId }),
						icon: AudioWaveformIcon, //TODO
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_categories(),
						url: resolve('/app/[courseId]/tutor/categories', { courseId }),
						icon: TagsIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_templates(),
						url: resolve('/app/[courseId]/tutor/templates', { courseId }),
						icon: TemplateIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_bonus(),
						url: resolve('/app/[courseId]/tutor/bonus', { courseId }),
						icon: SplitIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT],
					},
					{
						title: m.menu_tutor_announcements(),
						url: resolve('/app/[courseId]/tutor/announcements', { courseId }),
						icon: GalleryVerticalEndIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_emails(),
						url: resolve('/app/[courseId]/tutor/emails', { courseId }),
						icon: MailOpenIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					// {
					// 	title: m.menu_tutor_consultation(),
					// 	url: resolve('/app/[courseId]/tutor/consultation', { courseId }),
					// 	icon: CalendarIcon
					// }
				],
				requiredRoles: [
					CourseUserRoleEnum.GARANT,
					CourseUserRoleEnum.TUTOR,
					CourseUserRoleEnum.ADMIN,
				],
			},
			{
				type: MenuTreeType.CATEGORY,
				name: m.menu_student(),
				items: [
					{
						title: m.menu_student_results(),
						url: resolve('/app/[courseId]/student/results', { courseId }),
						icon: NotebookPenIcon, //TODO
					},
					{
						title: m.menu_student_materials(),
						url: resolve('/app/[courseId]/student/materials/[id]', { courseId, id: chapterId }),
						icon: AudioWaveformIcon, //TODO
					},
					{
						title: m.menu_student_terms(),
						url: resolve('/app/[courseId]/student/terms', { courseId }),
						icon: CalendarIcon, //TODO
					},
					{
						title: m.menu_student_tests(),
						url: resolve('/app/[courseId]/student/tests', { courseId }),
						icon: PenLineIcon, //TODO
					},
					{
						title: m.menu_student_homeworks(),
						url: resolve('/app/[courseId]/student/activities', { courseId }),
						icon: PenLineIcon, //TODO
					},
					// {
					// 	title: m.menu_student_consultation(),
					// 	url: resolve('/app/[courseId]/student/consultations', { courseId }),
					// 	icon: CalendarIcon
					// }
				],
				requiredRoles: [CourseUserRoleEnum.STUDENT],
			},
			{
				type: MenuTreeType.FLEX_GROW,
			},
			{
				type: MenuTreeType.CATEGORY,
				name: ``,
				items: [
					{
						title: m.menu_support_create(),
						fn: () => {
							window.open(
								resolve('/app/support/[id]', { id: '0' }) +
									'?origin=' +
									encodeURIComponent(page.url.toString()),
								'_blank',
							);
						},
						icon: LifeBuoyIcon,
					},
					{
						title: m.menu_support_view(),
						url: resolve('/app/support'),
						icon: LifeBuoyIcon,
					},
					{
						title: m.menu_recognizer(),
						url: resolve('/app/recognizer'),
						icon: QrCodeIcon,
						requiredRoles: [
							CourseUserRoleEnum.ADMIN,
							CourseUserRoleEnum.TUTOR,
							CourseUserRoleEnum.GARANT,
						],
					},
					{
						title: m.menu_usermanual(),
						url: asset('/usermanual.pdf'),
						icon: BookIcon,
						target: '_blank',
					},
				],
				requiredRoles: [],
			},
		];
	});
</script>

<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import NavUser from './nav-user.svelte';
	import CourseSwitcher from './course-switcher.svelte';
	import NavCategory, {
		MenuTreeType,
		type SidebarCategory,
		type SidebarFlex,
	} from './nav-category.svelte';
	import { m } from '$lib/paraglide/messages';
	import { CourseUserRoleEnum } from '$lib/api_types';
	import { page } from '$app/state';

	let { ref = $bindable(null), ...restProps }: ComponentProps<typeof Sidebar.Root> = $props();
</script>

<Sidebar.Root class="top-(--header-height) h-[calc(100svh-var(--header-height))]!" {...restProps}>
	<Sidebar.Header>
		<CourseSwitcher courseList={courseStore.availableCourses} />
	</Sidebar.Header>
	<Sidebar.Content>
		{#each menuTree as menuCategory, i (i)}
			{#if menuCategory.type == MenuTreeType.CATEGORY}
				<NavCategory {...menuCategory}></NavCategory>
			{:else if menuCategory.type == MenuTreeType.FLEX_GROW}
				<div class="flex-grow"></div>
			{/if}
		{/each}
	</Sidebar.Content>
	<Sidebar.Footer>
		<NavUser user={authStore.loggedUser} />
	</Sidebar.Footer>
</Sidebar.Root>
