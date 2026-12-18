// The notes, in localStorage: on the phone and in a browser alike. Each
// note's ID is a crypto.randomUUID().

export interface Note {
	id: string;
	title: string;
	created: number;
}

const KEY = 'notes';

class Notes {
	list = $state<Note[]>([]);

	/** Reads the notes; the server renders none, the device and the browser theirs. */
	load(): void {
		if (typeof localStorage === 'undefined') return;
		try {
			this.list = JSON.parse(localStorage.getItem(KEY) ?? '[]') as Note[];
		} catch {
			this.list = [];
		}
	}

	add(title: string): Note {
		const note = { id: crypto.randomUUID(), title, created: Date.now() };
		this.list = [note, ...this.list];
		this.save();
		return note;
	}

	remove(id: string): void {
		this.list = this.list.filter((n) => n.id !== id);
		this.save();
	}

	byId(id: string): Note | undefined {
		return this.list.find((n) => n.id === id);
	}

	private save(): void {
		localStorage.setItem(KEY, JSON.stringify(this.list));
	}
}

export const notes = new Notes();
