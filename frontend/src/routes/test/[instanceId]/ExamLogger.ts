// import { page } from '$app/state';
import { TestInstanceEventTypeEnum } from '$lib/api_types';
import { record } from '@rrweb/record';
import type { eventWithTime } from '@rrweb/types';
import { db } from '../../../lib/swdb';
import { API } from '$lib/services/api.svelte';
// import { API } from '$lib/services/api.svelte';

export interface ExamLoggerOptions {
	endpoint?: string;
	sendIntervalMs?: number;
	eventBatchSize?: number;
	rrwebBatchSize?: number;
	includeDebugWidget?: boolean;
	pageToken?: string;
	instanceId: string | null;
	testedUserId: number;
}

export interface ExamEvent {
	occuredAt: string; // ISO timestamp
	eventType: string; // event type
	eventData: any; // event detail payload
	pageToken: string;
}

type Listener = [
	EventTarget,
	string,
	EventListenerOrEventListenerObject,
	boolean | AddEventListenerOptions | undefined,
];

export default class ExamLogger {
	private config: Required<ExamLoggerOptions>;
	private debugEl: HTMLElement | null = null;
	private flushTimer: ReturnType<typeof setInterval>;
	private listeners: Listener[] = [];

	// TestEvents data
	private event_buffer: ExamEvent[] = [];
	private event_lastSendAt = Date.now();
	private event_running = false;

	// RRWeb data
	private rrweb_buffer: any[] = [];
	private rrweb_lastSendAt = Date.now();
	private rrweb_running = false;

	constructor(options: ExamLoggerOptions) {
		this.config = Object.assign(
			{
				endpoint: import.meta.env.VITE_API_URL + `/api/v2/tests/${options.instanceId}/telemetry`,
				sendIntervalMs: 5000, // 10 seconds
				eventBatchSize: 50,
				rrwebBatchSize: 200,
				includeDebugWidget: false,
				pageToken: '',
			},
			options,
		);
		this.installListeners();
		this.flushTimer = setInterval(() => this.maybeFlush(), this.config.sendIntervalMs);
	}

	public destroy() {
		this.rrweb_running = false;
		this.event_running = false;
		this.removeListeners();
		clearInterval(this.flushTimer);
		this.maybeFlush(true);
		if (this.debugEl) {
			this.debugEl.remove();
		}
	}

	public assignToken(token: string) {
		this.config.pageToken = token;
	}

	public rrweb_start() {
		this.rrweb_running = true;
		record({
			emit: this.rrweb_record.bind(this),
			blockClass: 'rr-ignore',
			blockSelector: '.katex',
			sampling: {},
			checkoutEveryNms: 10 * 60 * 1000, // Full snapshot every 10 minutes
			maskAllInputs: false,
			maskInputOptions: {
				password: true,
				email: false,
			},
			inlineStylesheet: false,
			slimDOMOptions: {
				comment: true,
				script: true,
			},
		});
	}

	private rrweb_record(event: eventWithTime) {
		if (this.rrweb_running) {
			this.rrweb_buffer.push(event);
			this.debug('RRWEB', event);
		}
	}

	public rrweb_stop() {
		this.rrweb_running = false;
		this.maybeFlush(true);
	}

	public event_start() {
		this.event_running = true;
	}

	public event_stop() {
		this.event_running = false;
		this.maybeFlush(true);
	}

	public record(
		eventType: TestInstanceEventTypeEnum,
		eventData: Record<string, any> = {},
		flush?: boolean,
	) {
		if (this.rrweb_running) {
			this.rrweb_buffer.push({
				type: 5,
				data: {
					tag: eventType,
					payload: eventData,
				},
				timestamp: Date.now(),
			});
		}
		if (this.event_running) {
			this.event_buffer.push({
				occuredAt: new Date().toISOString(),
				eventType,
				eventData,
				pageToken: this.config.pageToken,
			});
		}
		if (flush) {
			this.maybeFlush(true);
		}
		this.debug(eventType, eventData);
	}

	private async maybeFlush(force = false) {
		console.log('flushing', this.rrweb_buffer);
		if (this.rrweb_buffer.length > this.config.rrwebBatchSize) {
			this.rrweb_buffer = [];
		}
		if (
			(force ||
				this.rrweb_buffer.length >= this.config.rrwebBatchSize ||
				Date.now() - this.rrweb_lastSendAt >= this.config.sendIntervalMs) &&
			this.config.pageToken &&
			this.rrweb_buffer.length != 0
		) {
			this.rrweb_lastSendAt = Date.now();
			const batch = this.rrweb_buffer;
			this.rrweb_buffer = [];

			const compressedBlob = await new Response(
				new Blob([JSON.stringify(batch)]).stream().pipeThrough(new CompressionStream('gzip')),
			).blob();
			this.rrweb_saveBatch(compressedBlob);
		}

		if (this.event_buffer.length > this.config.eventBatchSize) {
			this.event_buffer = [];
		}
		if (
			(force ||
				this.event_buffer.length >= this.config.rrwebBatchSize ||
				Date.now() - this.event_lastSendAt >= this.config.sendIntervalMs) &&
			this.event_buffer.length != 0 &&
			this.config.pageToken
		) {
			this.event_lastSendAt = Date.now();
			const batch = this.event_buffer;
			this.event_buffer = [];

			this.event_saveBatch(batch);
		}
	}

	private async rrweb_saveBatch(eventsBlob: Blob) {
		const timeStamp = Date.now();
		let logId: number;

		try {
			logId = (await db.rrweb.add({
				data: eventsBlob,
				status: 'sending',
				timestamp: Date.now(),
				pageToken: this.config.pageToken,
				userId: this.config.testedUserId,
			})) as number;

			const formData = new FormData();
			formData.append('pageToken', this.config.pageToken);
			formData.append('userId', this.config.testedUserId.toString());
			formData.append('payload', eventsBlob, 'data.gz');

			const response = await API.request(
				import.meta.env.VITE_API_URL + `/api/v2/tests/${this.config.instanceId}/rrweb`,
				{
					method: 'POST',
					body: formData,
				},
			);

			if (response && response.success) {
				await db.rrweb.delete(logId);
			} else {
				await db.rrweb.update(logId, { status: 'failed' });
			}
		} catch (error) {
			console.error('RRWeb save failed:', error);

			if (typeof logId! !== 'undefined') {
				await db.rrweb.update(logId, {
					status: 'failed',
				});
			}
		}
	}

	private async event_saveBatch(events: any[]) {
		const timeStamp = Date.now();
		if (events.length == 0) return;
		const payload = JSON.stringify(events);
		let logId: number;

		const response = await API.request(
			import.meta.env.VITE_API_URL + `/api/v2/tests/${this.config.instanceId}/telemetry`,
			{
				method: 'POST',
				body: {
					events: JSON.parse(payload),
					pageToken: this.config.pageToken,
				},
			},
		);

		try {
			logId = (await db.eventlog.add({
				data: payload,
				status: 'sending',
				timestamp: timeStamp,
				pageToken: this.config.pageToken,
				userId: this.config.testedUserId,
			})) as number;

			if (response && response.success) {
				await db.eventlog.delete(logId);
			} else {
				await db.eventlog.update(logId, { status: 'failed' });
			}
		} catch (error) {
			console.error('Eventlog save failed:', error);

			if (typeof logId! !== 'undefined') {
				await db.eventlog.update(logId, {
					status: 'failed',
				});
			}
		}
	}

	rrweb_isSyncing = false;
	async rrweb_syncAllLogs() {
		// Prevent multiple sync processes from running at once
		if (this.rrweb_isSyncing) return -1;
		this.rrweb_isSyncing = true;

		try {
			// 1. Get all logs from the table
			// We sort by timestamp to ensure we send data in chronological order
			const allLogs = await db.rrweb.orderBy('timestamp').toArray();

			console.log(`[Sync] Attempting to send ${allLogs.length} pending batches...`);

			for (const log of allLogs) {
				try {
					const formData = new FormData();
					formData.append('pageToken', this.config.pageToken);
					formData.append('userId', log.userId.toString());
					formData.append('payload', log.data as Blob, 'data.gz');

					const response = await API.request(
						import.meta.env.VITE_API_URL + `/api/v2/tests/${this.config.instanceId}/rrweb`,
						{
							method: 'POST',
							body: formData,
						},
					);

					if (response && response.success) {
						// 3. Success -> Remove from IndexedDB
						await db.rrweb.delete(log.id!);
					} else {
						// Server returned an error (e.g., 500 or 429)
						// We update the status to failed and stop this sync cycle
						await db.rrweb.update(log.id!, { status: 'failed' });
					}
				} catch (error) {
					console.error('[Sync] Network unavailable, will retry later.', error);
				}
			}
		} catch (err) {
			console.error('[Sync] Critical error during synchronization:', err);
		} finally {
			this.rrweb_isSyncing = false;
		}

		try {
			// This counts all records in the 'logs' table
			return await db.rrweb.count();
		} catch (err) {
			console.error('Failed to count pending logs:', err);
			return 0;
		}
	}

	event_isSyncing = false;
	async eventlog_syncAllLogs() {
		// Prevent multiple sync processes from running at once
		if (this.event_isSyncing) return -1;
		this.event_isSyncing = true;

		try {
			// 1. Get all logs from the table
			// We sort by timestamp to ensure we send data in chronological order
			const allLogs = await db.eventlog.orderBy('timestamp').toArray();

			console.log(`[Sync] Attempting to send ${allLogs.length} pending batches...`);

			for (const log of allLogs) {
				try {
					const response = await API.request(
						import.meta.env.VITE_API_URL + `/api/v2/tests/${this.config.instanceId}/telemetry`,
						{
							method: 'POST',
							body: {
								events: JSON.parse(log.data),
								pageToken: this.config.pageToken,
							},
						},
					);

					if (response && response.success) {
						// 3. Success -> Remove from IndexedDB
						await db.eventlog.delete(log.id!);
					} else {
						// Server returned an error (e.g., 500 or 429)
						// We update the status to failed and stop this sync cycle
						await db.eventlog.update(log.id!, { status: 'failed' });
					}
				} catch (error) {
					console.error('[Sync] Network unavailable, will retry later.', error);
				}
			}
		} catch (err) {
			console.error('[Sync] Critical error during synchronization:', err);
		} finally {
			this.event_isSyncing = false;
		}

		try {
			// This counts all records in the 'logs' table
			return await db.eventlog.count();
		} catch (err) {
			console.error('Failed to count pending logs:', err);
			return 0;
		}
	}

	private debug(type: TestInstanceEventTypeEnum | 'RRWEB', detail: any) {
		if (!this.config.includeDebugWidget) return;
		if (!this.debugEl) {
			const el = document.createElement('div');
			el.id = 'exam-logger-debug';
			el.classList.add('rr-ignore');
			el.style.cssText =
				'position:fixed;right:12px;bottom:12px;z-index:99999;background:rgba(0,0,0,.75);color:#fff;font:12px system-ui;padding:10px;border-radius:10px;max-width:360px;max-height:200px;overflow:auto';
			el.innerHTML = `<strong>ExamLogger</strong><ul id="exam-logger-list"></ul>`;
			document.body.appendChild(el);
			this.debugEl = el;
		}
		const ul = this.debugEl.querySelector('#exam-logger-list') as HTMLElement;
		const li = document.createElement('li');
		li.textContent = `${new Date().toLocaleTimeString()} – ${type}`;
		ul.prepend(li);
		while (ul.children.length > 25) ul.removeChild(ul.lastChild!);
	}

	private installListeners() {
		const on = (
			target: EventTarget,
			type: string,
			fn: EventListenerOrEventListenerObject,
			opts?: boolean | AddEventListenerOptions,
		) => {
			target.addEventListener(type, fn, opts);
			this.listeners.push([target, type, fn, opts]);
		};
		['copy', 'cut', 'paste'].forEach((type) => {
			on(
				document,
				type,
				async (evt: Event) => {
					const e = evt as ClipboardEvent;
					const cb = e.clipboardData;

					const isTipTap = this.isTipTap(e.target as HTMLElement);

					if (!cb) {
						this.record(TestInstanceEventTypeEnum.CLIPBOARD, {
							type: e.type,
							isTipTap: isTipTap,
						});
						return;
					}

					let capturedText = '';
					let capturedHtml = '';

					if (type === 'paste') {
						// For paste, we read directly from the clipboard buffer
						capturedText = cb?.getData('text/plain') || '';
						capturedHtml = cb?.getData('text/html') || '';
					} else {
						// For copy/cut, we read the current UI selection
						const selection = window.getSelection();
						if (selection) {
							capturedText = selection.toString();

							// To get HTML, we clone the range into a temporary div
							if (selection.rangeCount > 0) {
								const container = document.createElement('div');
								container.appendChild(selection.getRangeAt(0).cloneContents());
								capturedHtml = container.innerHTML;
							}
						}
					}

					this.record(TestInstanceEventTypeEnum.CLIPBOARD, {
						type: e.type,
						isTipTap: isTipTap,
						content: capturedHtml || capturedText || '',
					});
					return;
				},
				true,
			);
		});
		on(
			document,
			'contextmenu',
			() => {
				this.record(TestInstanceEventTypeEnum.CONTEXTMENU, {});
			},
			true,
		);
		on(
			document,
			'dragstart',
			(evt: Event) => {
				const e = evt as DragEvent;
				const target = (e.target as HTMLElement).parentNode as HTMLElement;
				const isTipTap = this.isTipTap(target);

				let content = '';

				// Student copies content
				const selection = window.getSelection();
				if (selection) {
					content = selection.toString();
				}

				this.record(TestInstanceEventTypeEnum.DRAGSTART, {
					type: e.type,
					isTipTap: isTipTap,
					content: content,
				});
			},
			true,
		);
		on(
			document,
			'drop',
			(evt: Event) => {
				const e = evt as DragEvent;
				const isTipTap = this.isTipTap(e.target as HTMLElement);

				// Student inserts content
				const content =
					e.dataTransfer?.getData('text/html') || e.dataTransfer?.getData('text/plain') || '';

				this.record(TestInstanceEventTypeEnum.DROP, {
					type: e.type,
					isTipTap: isTipTap,
					content: content,
				});
			},
			true,
		);

		on(window, 'beforeprint', () => this.record(TestInstanceEventTypeEnum.PRINT, {}));
		on(document, 'visibilitychange', () => {
			if (document.visibilityState === 'hidden') {
				this.record(TestInstanceEventTypeEnum.TABHIDDEN, {}, true);
			} else {
				this.record(TestInstanceEventTypeEnum.TABVISIBLE, {});
			}
		});
		on(window, 'blur', () => this.record(TestInstanceEventTypeEnum.BLUR, {}));
		on(window, 'focus', () => this.record(TestInstanceEventTypeEnum.FOCUS, {}));
		on(document, 'fullscreenchange', () =>
			this.record(TestInstanceEventTypeEnum.FULLSCREEN, {
				isFullscreen: !!document.fullscreenElement,
			}),
		);
		let resizeTimer: any = null;
		on(window, 'resize', () => {
			clearTimeout(resizeTimer);
			resizeTimer = setTimeout(
				() =>
					this.record(TestInstanceEventTypeEnum.RESIZE, {
						iw: window.innerWidth,
						ih: window.innerHeight,
						ow: window.outerWidth,
						oh: window.outerHeight,
					}),
				150,
			);
		});

		on(window, 'hide', () => {
			this.record(TestInstanceEventTypeEnum.HIDE, {}, true);
		});
		on(window, 'unload', () => {
			this.record(TestInstanceEventTypeEnum.UNLOAD, {}, true);
		});
		on(window, 'pagehide', () => {
			this.record(TestInstanceEventTypeEnum.PAGEHIDE, {}, true);
		});

		on(window, 'online', () =>
			this.record(TestInstanceEventTypeEnum.NETWORK, { status: 'online' }),
		);
		on(window, 'offline', () =>
			this.record(TestInstanceEventTypeEnum.NETWORK, { status: 'offline' }),
		);

		on(document, 'compositionstart', () =>
			this.record(TestInstanceEventTypeEnum.COMPOSITION, {
				status: 'start',
			}),
		);
		on(document, 'compositionend', () =>
			this.record(TestInstanceEventTypeEnum.COMPOSITION, {
				status: 'end',
			}),
		);

		const watched = new Set([
			'c',
			'x',
			'v',
			'a',
			'p',
			's',
			'l',
			'k',
			'f',
			'o',
			'n',
			't',
			'w',
			'r',
			'z',
			'y',
		]);
		on(
			document,
			'keydown',
			(evt: Event) => {
				const e = evt as KeyboardEvent;
				console.log(e.key);
				const key = e.key.toLowerCase();
				if ((e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) && watched.has(key)) {
					this.record(TestInstanceEventTypeEnum.SHORTCUT, {
						key,
						ctrl: e.ctrlKey,
						meta: e.metaKey,
						alt: e.altKey,
						shift: e.shiftKey,
					});
				}
				if (key === 'printscreen') this.record(TestInstanceEventTypeEnum.PRINTSCREEN, {});
			},
			true,
		);
	}
	private removeListeners() {
		for (const [target, type, fn, opts] of this.listeners) {
			target.removeEventListener(type, fn, opts);
		}
		this.listeners = [];
	}

	private isTipTap(el: HTMLElement): boolean {
		if (el.nodeName == 'HTML') {
			return false;
		}
		if (el.classList.contains('tiptap')) {
			return true;
		}
		if (el.parentNode) {
			return this.isTipTap(el.parentNode as HTMLElement);
		}
		return false;
	}
}
