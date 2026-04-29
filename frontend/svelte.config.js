import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

const config = {
	preprocess: vitePreprocess({ script: true }),
	kit: {
		adapter: adapter({
			fallback: 'index.html'
		}),
		paths: {
			base: '/new'
		}
		// csp: {
		// 	mode: 'auto',
		// 	directives: {
		// 		'default-src': [
		// 			'self',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		],
		// 		'script-src': [
		// 			'self',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		],
		// 		'connect-src': [
		// 			'self',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		],
		// 		'worker-src': [
		// 			'self',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		],
		// 		'frame-src': [
		// 			'self',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		],
		// 		'frame-ancestors': [
		// 			'self',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		],
		// 		'img-src': [
		// 			'self',
		// 			'data:',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		],
		// 		'font-src': [
		// 			'self',
		// 			'data:',
		// 			'https://*.posthog.com',
		// 			'https://elogika.vsb.cz',
		// 			'https://elogika.vsb.cz:9001',
		// 			'https://localhost:9000'
		// 		]
		// 	}
		// }
	}
};

export default config;
