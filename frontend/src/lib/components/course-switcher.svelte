<script lang="ts">
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import { useSidebar } from '$lib/components/ui/sidebar/index.js';
	import type { CourseUserRoleEnum, LoggedUserCourseDTO2 } from '$lib/api_types';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import AudioWaveformIcon from '@lucide/svelte/icons/audio-waveform';
	import CalendarDaysIcon from '@lucide/svelte/icons/calendar-days';
	import { m } from '$lib/paraglide/messages';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { courseStore, currentAcademicYear } from '$lib/stores';
	import { resolve } from '$app/paths';
	import type { ResolvedPathname } from '$app/types';

	let { courseList }: { courseList: LoggedUserCourseDTO2[] } = $props();

	const defaultYear = currentAcademicYear();

	// Mirrors the store selection (restored from session/localStorage),
	// so a refresh keeps the user in the same course and academic year.
	let selectedYear = $derived(courseStore.activeYear);

	let years = $derived(
		courseList
			.map((c) => c.year)
			.filter((value: number, index: number, array: number[]) => array.indexOf(value) === index)
			.sort((a, b) => {
				return a - b;
			}),
	);

	let coursesInYear = $derived(courseList.filter((c) => c.year == courseStore.activeYear));

	function getRedirectPathOnCourseChange(
		currentPath: string,
		newCourse: LoggedUserCourseDTO2,
	): ResolvedPathname | false {
		let match;

		// TODO add every possible route to re-route on course change

		// admin course
		match = currentPath.match(/^\/app\/admin(.*)$/);
		if (match) {
			// Add logic to verify if questionId is valid for newCourseId
			return false;
		}

		// Question management
		match = currentPath.match(/^\/app\/(\d+)\/tutor\/questions(\/(\d+))?$/);
		if (match) {
			// Add logic to verify if questionId is valid for newCourseId
			return resolve(`/app/[courseId]/tutor/questions`, { courseId: String(newCourse.id) });
		}
		// Chapter management
		match = currentPath.match(/^\/app\/(\d+)\/tutor\/chapters\/(\d+)$/);
		if (match) {
			// TODO Add logic to verify if questionId is valid for newCourseId
			return resolve(`/app/[courseId]/tutor/chapters/[id]`, {
				courseId: String(newCourse.id),
				id: String(newCourse.chapterId),
			});
		}

		// TODO add whole menu here (or figure out a way to append it to menu item structure)

		// Add more route matching logic here
		return resolve(`/app/[courseId]`, {
			courseId: String(newCourse.id),
		});
	}

	function yearChange(year: number) {
		// The store finds the same course by full name, then by shortcut and
		// finally falls back to the first course of the selected year.
		const next = courseStore.selectYear(year);
		if (!next) return;

		const redirectTo = getRedirectPathOnCourseChange(page.url.pathname, next);
		if (redirectTo) goto(redirectTo);
	}

	function courseChange(course: LoggedUserCourseDTO2) {
		courseStore.activeCourse = course;

		const redirectTo = getRedirectPathOnCourseChange(page.url.pathname, course);
		if (redirectTo) goto(redirectTo);
	}

	const sidebar = useSidebar();
</script>

<Sidebar.Menu>
	<Sidebar.MenuItem>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger class="w-full">
				<Sidebar.MenuButton
					size="lg"
					class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
				>
					<div
						class="bg-sidebar-primary text-sidebar-primary-foreground flex aspect-square size-8 items-center justify-center rounded-lg"
					>
						<CalendarDaysIcon class="size-4" />
					</div>
					{#if selectedYear}
						<div class="grid flex-1 text-left text-sm leading-tight">
							<span class="truncate font-medium">
								{m.academic_year()}
							</span>
							<span class="truncate text-xs">
								{selectedYear}/{selectedYear + 1}
								{selectedYear == defaultYear ? '[Current]' : ''}
							</span>
						</div>
					{:else}
						<div class="grid flex-1 text-left text-sm leading-tight">
							<span class="truncate font-medium">{m.no_course_available()}</span>
						</div>
					{/if}
					<ChevronsUpDownIcon class="ml-auto" />
				</Sidebar.MenuButton>
			</DropdownMenu.Trigger>
			<DropdownMenu.Content
				class="w-(--bits-dropdown-menu-anchor-width) min-w-56 rounded-lg"
				align="start"
				side={sidebar.isMobile ? 'bottom' : 'right'}
				sideOffset={4}
			>
				<DropdownMenu.Label class="text-muted-foreground text-xs">
					{m.academic_years()}
				</DropdownMenu.Label>
				{#each years as year (year)}
					<DropdownMenu.Item
						onSelect={() => {
							yearChange(year);
						}}
						class="gap-2 p-2 {selectedYear === year ? 'font-bold' : ''}"
					>
						{year}/{year + 1}
						{year == defaultYear ? '[Current]' : ''}
					</DropdownMenu.Item>
				{/each}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger class="w-full">
				<Sidebar.MenuButton
					size="lg"
					class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
				>
					<div
						class="bg-sidebar-primary text-sidebar-primary-foreground flex aspect-square size-8 items-center justify-center rounded-lg"
					>
						<AudioWaveformIcon class="size-4" />
					</div>
					{#if courseStore.activeCourse}
						<div class="grid flex-1 text-left text-sm leading-tight">
							<span class="truncate font-medium">{m.course()}</span>
							<span class="truncate text-xs">{courseStore.activeCourse.name}</span>
						</div>
					{:else}
						<div class="grid flex-1 text-left text-sm leading-tight">
							<span class="truncate font-medium">{m.no_course_available()}</span>
						</div>
					{/if}
					<ChevronsUpDownIcon class="ml-auto" />
				</Sidebar.MenuButton>
			</DropdownMenu.Trigger>
			<DropdownMenu.Content
				class="w-(--bits-dropdown-menu-anchor-width) min-w-56 rounded-lg"
				align="start"
				side={sidebar.isMobile ? 'bottom' : 'right'}
				sideOffset={4}
			>
				<DropdownMenu.Label class="text-muted-foreground text-xs">{m.courses()}</DropdownMenu.Label>
				{#each coursesInYear as course (course.id)}
					<DropdownMenu.Item
						onSelect={() => {
							courseChange(course);
						}}
						class="gap-2 p-2 {courseStore.activeCourse?.id === course.id ? 'font-bold' : ''}"
					>
						{course.name}
					</DropdownMenu.Item>
				{/each}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger class="w-full">
				<Sidebar.MenuButton
					size="lg"
					class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
				>
					<div
						class="bg-sidebar-primary text-sidebar-primary-foreground flex aspect-square size-8 items-center justify-center rounded-lg"
					>
						<AudioWaveformIcon class="size-4" />
					</div>
					{#if courseStore.activeRole}
						<div class="grid flex-1 text-left text-sm leading-tight">
							<span class="truncate font-medium">{m.role()}</span>
							<span class="truncate text-xs">{courseStore.activeRole}</span>
						</div>
					{:else}
						<div class="grid flex-1 text-left text-sm leading-tight">
							<span class="truncate font-medium">{m.role_no_available()}</span>
						</div>
					{/if}
					<ChevronsUpDownIcon class="ml-auto" />
				</Sidebar.MenuButton>
			</DropdownMenu.Trigger>
			<DropdownMenu.Content
				class="w-(--bits-dropdown-menu-anchor-width) min-w-56 rounded-lg"
				align="start"
				side={sidebar.isMobile ? 'bottom' : 'right'}
				sideOffset={4}
			>
				<DropdownMenu.Label class="text-muted-foreground text-xs"
					>{m.user_roles()}</DropdownMenu.Label
				>
				{#each courseStore.activeCourse?.roles ?? [] as role (role)}
					<DropdownMenu.Item
						onSelect={() => {
							courseStore.activeRole = role as CourseUserRoleEnum;
						}}
						class="gap-2 p-2"
					>
						{role}
					</DropdownMenu.Item>
				{/each}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</Sidebar.MenuItem>
</Sidebar.Menu>
