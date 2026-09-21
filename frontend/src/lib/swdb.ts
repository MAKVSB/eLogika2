import Dexie, { type Table } from 'dexie';

interface RRWebBatch<T> {
	id?: number;
	userId: number;
	data: T;
	status: 'sending' | 'failed';
	timestamp: number;
	pageToken: string;
}

class RRWebDatabase extends Dexie {
	rrweb!: Table<RRWebBatch<Blob>>;
	eventlog!: Table<RRWebBatch<string>>;

	constructor() {
		super('RRWebLogDB');
		this.version(1).stores({
			rrweb: '++id, status, timestamp', // indexujeme status pro rychlé hledání failed logů
			eventlog: '++id, status, timestamp', // indexujeme status pro rychlé hledání failed logů
		});
	}
}

export const db = new RRWebDatabase();

export async function isStorageAvailable(): Promise<{ available: boolean; error?: string }> {
	try {
		// 1. Zkusíme vytvořit dočasnou DB pro test
		const testDb = new Dexie('AvailabilityCheckDB');
		testDb.version(1).stores({ test: '++id' });

		// 2. Pokusíme se ji otevřít (to odhalí většinu problémů s právy/anonymním režimem)
		await testDb.open();

		// 3. Zkusíme reálný zápis (to odhalí plný disk)
		await testDb.table('test').add({ date: Date.now() });

		// 4. Úklid
		await testDb.delete();

		return { available: true };
	} catch (err: any) {
		console.error('Storage check failed:', err);

		// Dexie vrací specifické názvy chyb, které jsou užitečné pro UI
		let message = 'Váš prohlížeč nepodporuje místní úložiště.';

		if (err.name === 'QuotaExceededError') {
			message = 'Máte plný disk. Pro pokračování smažte nepotřebné soubory.';
		} else if (err.name === 'SecurityError') {
			message =
				'Váš prohlížeč blokuje zápis (pravděpodobně anonymní režim). Vypněte jej pro spuštění testu.';
		}

		return { available: false, error: message };
	}
}
