import { describe, expect, it } from 'vitest';
import { dropIndex, estimateDrop, keyTarget, locate, moveCard, type KanbanColumn } from './kanban.js';

const board = (): KanbanColumn[] => [
	{ id: 'todo', title: 'To do', cards: [{ id: 1, title: 'a' }, { id: 2, title: 'b' }, { id: 3, title: 'c' }] },
	{ id: 'doing', title: 'Doing', cards: [{ id: 4, title: 'd' }] },
	{ id: 'done', title: 'Done', cards: [] }
];
const ids = (cols: KanbanColumn[]) => cols.map((c) => c.cards.map((x) => x.id));

describe('kanban', () => {
	it('finds cards', () => {
		expect(locate(board(), 3)).toEqual({ col: 0, index: 2 });
		expect(locate(board(), 4)).toEqual({ col: 1, index: 0 });
		expect(locate(board(), 9)).toBeNull();
	});
	it('moves a card within a column and between columns, without changing the input', () => {
		const b = board();
		expect(ids(moveCard(b, 1, 0, 2))).toEqual([[2, 3, 1], [4], []]);
		expect(ids(moveCard(b, 3, 0, 0))).toEqual([[3, 1, 2], [4], []]);
		expect(ids(moveCard(b, 2, 1, 0))).toEqual([[1, 3], [2, 4], []]);
		expect(ids(moveCard(b, 2, 1, 9))).toEqual([[1, 3], [4, 2], []]);
		expect(ids(moveCard(b, 4, 2, 0))).toEqual([[1, 2, 3], [], [4]]);
		expect(ids(b)).toEqual([[1, 2, 3], [4], []]);
		expect(moveCard(b, 9, 1, 0)).toBe(b);
		expect(moveCard(b, 1, 5, 0)).toBe(b);
	});
	it('moves a picked-up card with the arrow keys', () => {
		const b = board();
		expect(keyTarget(b, { col: 0, index: 1 }, 'ArrowUp')).toEqual({ col: 0, index: 0 });
		expect(keyTarget(b, { col: 0, index: 0 }, 'ArrowUp')).toEqual({ col: 0, index: 0 });
		expect(keyTarget(b, { col: 0, index: 1 }, 'ArrowDown')).toEqual({ col: 0, index: 2 });
		expect(keyTarget(b, { col: 0, index: 2 }, 'ArrowDown')).toEqual({ col: 0, index: 2 });
		expect(keyTarget(b, { col: 0, index: 2 }, 'ArrowRight')).toEqual({ col: 1, index: 1 });
		expect(keyTarget(b, { col: 1, index: 0 }, 'ArrowRight')).toEqual({ col: 2, index: 0 });
		expect(keyTarget(b, { col: 2, index: 0 }, 'ArrowRight')).toEqual({ col: 2, index: 0 });
		expect(keyTarget(b, { col: 0, index: 2 }, 'Home')).toEqual({ col: 0, index: 0 });
		expect(keyTarget(b, { col: 0, index: 0 }, 'End')).toEqual({ col: 0, index: 2 });
		expect(keyTarget(b, { col: 0, index: 0 }, 'x')).toBeNull();
	});
	it('drops at the index the pointer is over', () => {
		expect(dropIndex([10, 50, 90], 0)).toBe(0);
		expect(dropIndex([10, 50, 90], 30)).toBe(1);
		expect(dropIndex([10, 50, 90], 100)).toBe(3);
		expect(dropIndex([], 100)).toBe(0);
	});
	it('estimates a drop from the distance moved when nothing can be measured', () => {
		const b = board();
		expect(estimateDrop(b, { col: 0, index: 0 }, 290, 0, 284, 80)).toEqual({ col: 1, index: 0 });
		expect(estimateDrop(b, { col: 0, index: 0 }, 290, 400, 284, 80)).toEqual({ col: 1, index: 1 });
		expect(estimateDrop(b, { col: 0, index: 0 }, 0, 170, 284, 80)).toEqual({ col: 0, index: 2 });
		expect(estimateDrop(b, { col: 0, index: 1 }, -900, -500, 284, 80)).toEqual({ col: 0, index: 0 });
		expect(estimateDrop(b, { col: 0, index: 0 }, 2000, 0, 284, 80)).toEqual({ col: 2, index: 0 });
	});
});
