import { describe, test, expect, vi } from 'vitest';
import '@testing-library/jest-dom/vitest';
import { render } from '@testing-library/svelte';

// The root page only decides where to redirect, so navigation is mocked to keep the
// test offline (there is no SvelteKit client runtime in jsdom).
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));

import Page from './+page.svelte';

describe('/+page.svelte', () => {
	test('renders the page loader while redirecting', () => {
		const { container } = render(Page);
		expect(container.querySelector('svg')).toBeInTheDocument();
	});
});
