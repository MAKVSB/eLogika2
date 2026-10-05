import { paraglideVitePlugin } from '@inlang/paraglide-js';
import tailwindcss from '@tailwindcss/vite';
import { svelteTesting } from '@testing-library/svelte/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import fs from 'fs';
import path from 'path';

/**
 * Local HTTPS certificates are git-ignored, therefore they only exist on developer machines.
 * Loading them is skipped in pipelines (CI) and whenever the files are not present, so that
 * `vite build` and the test runner work in environments without certificates.
 */
function localHttpsConfig() {
	const isCI =
		process.env.CI === 'true' ||
		process.env.CONTINUOUS_INTEGRATION === 'true' ||
		process.env.GITHUB_ACTIONS === 'true' ||
		process.env.GITLAB_CI === 'true' ||
		process.env.BUILD_ID !== undefined; // Jenkins

	if (isCI || process.env.VITE_HTTPS === 'false') {
		return undefined;
	}

	const keyPath = path.resolve('./../backend/localhost.key');
	const certPath = path.resolve('./../backend/localhost.crt');

	if (!fs.existsSync(keyPath) || !fs.existsSync(certPath)) {
		return undefined;
	}

	return {
		key: fs.readFileSync(keyPath),
		cert: fs.readFileSync(certPath),
	};
}

const https = localHttpsConfig();

export default defineConfig({
	server: https
		? {
				https,
			}
		: undefined,
	preview: https
		? {
				https,
			}
		: undefined,
	plugins: [
		tailwindcss(),
		sveltekit(),
		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			strategy: ['localStorage', 'cookie', 'baseLocale'],
		}),
	],
	test: {
		workspace: [
			{
				extends: './vite.config.ts',
				plugins: [svelteTesting()],
				test: {
					name: 'client',
					environment: 'jsdom',
					clearMocks: true,
					include: ['src/**/*.svelte.{test,spec}.{js,ts}'],
					exclude: ['src/lib/server/**'],
					setupFiles: ['./vitest-setup-client.ts'],
				},
			},
			{
				extends: './vite.config.ts',
				test: {
					name: 'server',
					environment: 'node',
					include: ['src/**/*.{test,spec}.{js,ts}'],
					exclude: ['src/**/*.svelte.{test,spec}.{js,ts}'],
				},
			},
		],
	},
	build: {
		sourcemap: true,
	},
});
