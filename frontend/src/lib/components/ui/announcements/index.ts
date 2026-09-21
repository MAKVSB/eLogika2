import { m } from '$lib/paraglide/messages';
import Announcements from './Announcements.svelte';

const ColorOptions = [
	{
		value: 'red',
		display: m.color({ color: 'red' }),
	},
	{
		value: 'yellow',
		display: m.color({ color: 'yellow' }),
	},
	{
		value: 'green',
		display: m.color({ color: 'green' }),
	},
	{
		value: 'blue',
		display: m.color({ color: 'blue' }),
	},
];

export { Announcements, ColorOptions };
