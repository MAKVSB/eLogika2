import type { CodeBlockOptions } from '@tiptap/extension-code-block';
import CodeBlock from '@tiptap/extension-code-block';

import { LowlightPlugin } from './lowlight-plugin.js';

export interface CodeBlockLowlightOptions extends CodeBlockOptions {
	/**
	 * The lowlight instance.
	 */
	lowlight: any;
}

/**
 * This extension allows you to highlight code blocks with lowlight.
 * @see https://tiptap.dev/api/nodes/code-block-lowlight
 */
export const CodeBlockLowlight = CodeBlock.extend<Partial<CodeBlockLowlightOptions>>({
	addAttributes() {
		return {
			language: {
				language: 'latex',
				// How it's rendered in the HTML
				renderHTML: (attributes) => undefined,
				// How it's parsed from loaded HTML
				parseHTML: (element) => undefined,
			},
			filename: {
				default: undefined,
				// How it's rendered in the HTML
				renderHTML: (attributes) => undefined,
				// How it's parsed from loaded HTML
				parseHTML: (element) => undefined,
			},
			hash: {
				default: undefined,
				// How it's rendered in the HTML
				renderHTML: (attributes) => undefined,
				// How it's parsed from loaded HTML
				parseHTML: (element) => undefined,
			},
			id: {
				default: 0,
				// How it's rendered in the HTML
				renderHTML: (attributes) => undefined,
				// How it's parsed from loaded HTML
				parseHTML: (element) => undefined,
			},
		};
	},

	addOptions() {
		return {
			...this.parent?.(),
			lowlight: {},
			languageClassPrefix: 'language-',
			exitOnTripleEnter: true,
			exitOnArrowDown: true,
			defaultLanguage: null,
			HTMLAttributes: {},
		};
	},

	addProseMirrorPlugins() {
		return [
			...(this.parent?.() || []),
			LowlightPlugin({
				name: this.name,
				lowlight: this.options.lowlight,
				defaultLanguage: this.options.defaultLanguage,
			}),
		];
	},
});
