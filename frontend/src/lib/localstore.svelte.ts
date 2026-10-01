import { browser } from '$app/environment';

type StorageKind = 'local' | 'session';

function getStorage(kind: StorageKind): Storage | undefined {
	if (!browser) return undefined;
	try {
		return kind === 'session' ? sessionStorage : localStorage;
	} catch {
		return undefined;
	}
}

class StorageStore<T> {
	value = $state<T>() as T;
	key = '';
	private readonly storage: Storage | undefined;

	constructor(key: string, value: T, kind: StorageKind) {
		this.key = key;
		this.value = value;
		this.storage = getStorage(kind);

		if (this.storage) {
			try {
				const item = this.storage.getItem(key);
				if (item) this.value = this.deserialize(item);
			} catch (err) {
				console.error(`Failed to read "${key}" from ${kind}Storage`, err);
			}
		}

		$effect.root(() => {
			$effect(() => {
				const storage = this.storage;
				if (!storage) return;

				try {
					if (this.value == null) {
						storage.removeItem(this.key);
					} else {
						storage.setItem(this.key, this.serialize(this.value));
					}
				} catch (err) {
					console.error(`Failed to write "${this.key}" to ${kind}Storage`, err);
				}
			});
			return () => {};
		});
	}

	serialize(value: T): string {
		return JSON.stringify(value);
	}

	deserialize(item: string): T {
		return JSON.parse(item);
	}
}

export class LocalStore<T> extends StorageStore<T> {
	constructor(key: string, value: T) {
		super(key, value, 'local');
	}
}

export function localStore<T>(key: string, value: T) {
	return new LocalStore(key, value);
}

export class SessionStore<T> extends StorageStore<T> {
	constructor(key: string, value: T) {
		super(key, value, 'session');
	}
}

export function sessionStore<T>(key: string, value: T) {
	return new SessionStore(key, value);
}
