import { asset } from '$app/paths';
import { browser } from '$app/environment';
import { SvelteDate } from 'svelte/reactivity';

let maintenanceData = $state<
	{
		title_cs: string;
		title_en: string;
		description_cs: string;
		description_en: string;
		critical: boolean;
		logout: boolean;
		schedule: {
			showStart: string;
			start: string;
			end: string;
		};
	}[]
>();
let maintenanceLoaded = $state(false);

async function load() {
	if (maintenanceLoaded) return;
	if (browser) {
		//Check maintenance status
		const response = await fetch(asset('/maintenance.json'));

		if (response.ok) {
			maintenanceData = await response.json();
		}
	}
	maintenanceLoaded = true;
}

export async function getMaintenances() {
	await load();
	const now = new SvelteDate().getTime();

	return maintenanceData?.filter(
		(a) =>
			new SvelteDate(a.schedule.showStart).getTime() < now &&
			new SvelteDate(a.schedule.end).getTime() > now,
	);
}

export async function getTopMaintenances() {
	await load();
	const now = new SvelteDate().getTime();

	return maintenanceData?.filter(
		(a) =>
			new SvelteDate(a.schedule.showStart).getTime() < now &&
			new SvelteDate(a.schedule.end).getTime() > now &&
			a.critical == true,
	);
}

export async function shouldLogout(): Promise<boolean> {
	await load();
	const now = new SvelteDate().getTime();

	return (
		maintenanceData?.filter(
			(a) =>
				new SvelteDate(a.schedule.start).getTime() < now &&
				new SvelteDate(a.schedule.end).getTime() > now &&
				a.logout,
		).length != 0
	);
}
