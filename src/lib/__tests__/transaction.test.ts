import { describe, expect, it } from 'vitest';

import { rankTransactionTagIds } from '../transaction.ts';

describe('rankTransactionTagIds', () => {
    it('ranks usage count before recency and uses the newest occurrence to break ties', () => {
        expect(rankTransactionTagIds([
            { time: 20, tagIds: ['frequent', 'old'] },
            { time: 40, tagIds: ['recent'] },
            { time: 10, tagIds: ['frequent', 'old'] },
            { time: 50, tagIds: ['frequent'] },
            { time: 60, tagIds: ['recent'] }
        ])).toEqual(['frequent', 'recent', 'old']);
    });

    it('counts a tag once per transaction and ignores transactions with no tags', () => {
        expect(rankTransactionTagIds([
            { time: 8, tagIds: ['duplicate', 'duplicate'] },
            { time: 10, tagIds: [] },
            { time: 9, tagIds: ['newer'] }
        ])).toEqual(['newer', 'duplicate']);
        expect(rankTransactionTagIds([])).toEqual([]);
    });
});
