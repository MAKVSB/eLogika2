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
	import GlobalState from '$lib/shared.svelte';
	import { base } from '$app/paths';

	let menuTree: (SidebarCategory | SidebarFlex)[] = $derived.by(() => {
		return [
			{
				name: m.menu_administrator(),
				type: MenuTreeType.CATEGORY,
				items: [
					{
						title: m.menu_administrator_courses(),
						url: base + `/app/admin/courses`,
						icon: GalleryVerticalEndIcon,
					},
					{
						title: m.menu_administrator_users(),
						url: base + `/app/admin/users`,
						icon: UsersIcon,
					},
					{
						title: m.menu_tutor_announcements(),
						url: base + `/app/admin/announcements`,
						icon: GalleryVerticalEndIcon,
					},
					{
						title: m.menu_tutor_emails(),
						url: base + `/app/admin/emails`,
						icon: MailOpenIcon,
					},
					{
						title: m.menu_tutor_maintenance(),
						url: base + `/app/admin/maintenance`,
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
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/course`,
						icon: GalleryVerticalEndIcon,
					},
					{
						title: m.menu_tutor_courseitems(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/courseitems`,
						icon: GalleryVerticalEndIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_classes(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/classes`,
						icon: UsersIcon,
					},
					{
						title: m.menu_tutor_users(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/users`,
						icon: UsersIcon,
					},
					{
						title: m.menu_tutor_questions(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/questions/`,
						icon: QuestionIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_chapters(),
						url:
							base +
							`/app/${GlobalState.activeCourse?.id}/tutor/chapters/${GlobalState.activeCourse?.chapterId}`,
						icon: AudioWaveformIcon, //TODO
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_categories(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/categories/`,
						icon: TagsIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_templates(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/templates`,
						icon: TemplateIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_bonus(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/bonus`,
						icon: SplitIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT],
					},
					{
						title: m.menu_tutor_announcements(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/announcements`,
						icon: GalleryVerticalEndIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					{
						title: m.menu_tutor_emails(),
						url: base + `/app/${GlobalState.activeCourse?.id}/tutor/emails`,
						icon: MailOpenIcon,
						requiredRoles: [CourseUserRoleEnum.GARANT, CourseUserRoleEnum.TUTOR],
					},
					// {
					// 	title: m.menu_tutor_consultation(),
					// 	url: base+`/app/${GlobalState.activeCourse?.id}/tutor/consultation`,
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
						url: base + `/app/${GlobalState.activeCourse?.id}/student/results`,
						icon: NotebookPenIcon, //TODO
					},
					{
						title: m.menu_student_materials(),
						url:
							base +
							`/app/${GlobalState.activeCourse?.id}/student/materials/${GlobalState.activeCourse?.chapterId}`,
						icon: AudioWaveformIcon, //TODO
					},
					{
						title: m.menu_student_terms(),
						url: base + `/app/${GlobalState.activeCourse?.id}/student/terms`,
						icon: CalendarIcon, //TODO
					},
					{
						title: m.menu_student_tests(),
						url: base + `/app/${GlobalState.activeCourse?.id}/student/tests`,
						icon: PenLineIcon, //TODO
					},
					{
						title: m.menu_student_homeworks(),
						url: base + `/app/${GlobalState.activeCourse?.id}/student/activities`,
						icon: PenLineIcon, //TODO
					},
					// {
					// 	title: m.menu_student_consultation(),
					// 	url: base+`/app/${GlobalState.activeCourse?.id}/student/consultations`,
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
								base + `/app/support/0?origin=` + encodeURIComponent(page.url.toString()),
								'_blank',
							);
						},
						icon: LifeBuoyIcon,
					},
					{
						title: m.menu_support_view(),
						url: base + `/app/support`,
						icon: LifeBuoyIcon,
					},
					{
						title: m.menu_recognizer(),
						url: base + `/app/recognizer`,
						icon: QrCodeIcon,
						requiredRoles: [
							CourseUserRoleEnum.ADMIN,
							CourseUserRoleEnum.TUTOR,
							CourseUserRoleEnum.GARANT,
						],
					},
					{
						title: m.menu_usermanual(),
						url: base + `/usermanual.pdf`,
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
		{#if GlobalState.loggedUser != null}
			<CourseSwitcher courses={GlobalState.availableCourses} />
		{/if}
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
		{#if GlobalState.loggedUser != null}
			<NavUser bind:user={GlobalState.loggedUser} />
		{/if}
	</Sidebar.Footer>
</Sidebar.Root>
