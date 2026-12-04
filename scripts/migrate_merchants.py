#!/usr/bin/env python3
"""
Migrate MOZE merchants into ezBookkeeping (Option B: TransactionTagGroup '商家')
and associate matching `[<merchant_name>]` transactions via `transaction_tag_index`.

Usage:
  # Preview (no DB writes):
  python3 scripts/migrate_merchants.py --db data/ezbookkeeping.db --csv MOZE.csv --dry-run

  # Apply migration:
  python3 scripts/migrate_merchants.py --db data/ezbookkeeping.db --csv MOZE.csv

  # Specify username if DB has multiple users:
  python3 scripts/migrate_merchants.py --db data/ezbookkeeping.db --csv MOZE.csv --username jc
"""

import argparse
import collections
import csv
import os
import re
import sqlite3
import sys
import time

MERCHANT_GROUP_NAME = "商家"

# ezBookkeeping InternalUuidGenerator bit layout:
# 63 bits = unixTime(32) << 31 | uuidType(4) << 27 | serverId(8) << 19 | seqId(19)
UUID_TYPE_TAG = 5
UUID_TYPE_TAG_INDEX = 6
UUID_TYPE_TAG_GROUP = 10
UUID_SEQ_MASK = (1 << 19) - 1

BRACKET_RE = re.compile(r"\[([^\[\]]+)\]")


class EzUuidGenerator:
    """Generates ezBookkeeping-compatible 63-bit Snowflake IDs."""

    def __init__(self, server_id: int = 0):
        self.server_id = server_id & 0xFF
        self.base_time = int(time.time())
        self.seq = collections.defaultdict(int)

    def next_id(self, uuid_type: int) -> int:
        s = self.seq[uuid_type]
        if s >= UUID_SEQ_MASK:
            self.base_time += 1
            self.seq[uuid_type] = 0
            s = 0
        self.seq[uuid_type] = s + 1
        return (
            ((self.base_time & 0xFFFFFFFF) << 31)
            | ((uuid_type & 0xF) << 27)
            | ((self.server_id & 0xFF) << 19)
            | (s & UUID_SEQ_MASK)
        )


def load_merchants_from_csv(csv_path: str) -> list[tuple[str, int]]:
    """Return list of (merchant_name, count) sorted by frequency desc, then name asc."""
    counts = collections.Counter()
    with open(csv_path, "r", encoding="utf-8-sig", newline="") as f:
        reader = csv.DictReader(f)
        if not reader.fieldnames or "商家" not in reader.fieldnames:
            raise ValueError(f"CSV {csv_path} does not contain a '商家' column. Found: {reader.fieldnames}")
        for row in reader:
            name = (row.get("商家") or "").strip()
            if name:
                counts[name] += 1
    return sorted(counts.items(), key=lambda kv: (-kv[1], kv[0]))


def load_merchants_from_txt(txt_path: str) -> list[tuple[str, int]]:
    """Return list of (merchant_name, 0) preserving file order (deduplicated)."""
    seen = set()
    result = []
    with open(txt_path, "r", encoding="utf-8-sig") as f:
        for line in f:
            name = line.strip()
            if name and name not in seen:
                seen.add(name)
                result.append((name, 0))
    return result


def resolve_user(cur: sqlite3.Cursor, username: str | None) -> tuple[int, str]:
    users = cur.execute(
        "SELECT uid, username FROM user WHERE deleted = 0 ORDER BY uid ASC"
    ).fetchall()
    if not users:
        raise RuntimeError("No active users found in database.")
    if username:
        for uid, uname in users:
            if uname == username:
                return uid, uname
        raise RuntimeError(f"User {username!r} not found. Available: {[u[1] for u in users]}")
    if len(users) == 1:
        return users[0][0], users[0][1]
    raise RuntimeError(
        f"Multiple users found ({[u[1] for u in users]}). Please specify --username."
    )


def migrate(db_path: str, merchants: list[tuple[str, int]], username: str | None, dry_run: bool) -> None:
    if not os.path.exists(db_path):
        raise FileNotFoundError(f"Database not found: {db_path}")

    conn = sqlite3.connect(db_path)
    cur = conn.cursor()
    uid, uname = resolve_user(cur, username)
    now = int(time.time())
    uuid_gen = EzUuidGenerator(server_id=0)

    print(f"Target DB: {db_path}")
    print(f"Target User: {uname} (uid={uid})")
    print(f"Source Merchants: {len(merchants)}")
    print(f"Mode: {'DRY-RUN (no writes)' if dry_run else 'APPLY'}")
    print("-" * 60)

    # 1. Ensure '商家' transaction_tag_group exists
    group_row = cur.execute(
        "SELECT tag_group_id, display_order FROM transaction_tag_group "
        "WHERE uid = ? AND deleted = 0 AND name = ? LIMIT 1",
        (uid, MERCHANT_GROUP_NAME),
    ).fetchone()

    if group_row:
        merchant_group_id = group_row[0]
        print(f"[TagGroup] Found existing '{MERCHANT_GROUP_NAME}' (tag_group_id={merchant_group_id})")
    else:
        max_group_order = cur.execute(
            "SELECT COALESCE(MAX(display_order), 0) FROM transaction_tag_group "
            "WHERE uid = ? AND deleted = 0",
            (uid,),
        ).fetchone()[0]
        merchant_group_id = uuid_gen.next_id(UUID_TYPE_TAG_GROUP)
        print(f"[TagGroup] Will create '{MERCHANT_GROUP_NAME}' (tag_group_id={merchant_group_id}, order={max_group_order + 1})")
        if not dry_run:
            cur.execute(
                """
                INSERT INTO transaction_tag_group
                    (tag_group_id, uid, deleted, name, display_order,
                     created_unix_time, updated_unix_time, deleted_unix_time)
                VALUES (?, ?, 0, ?, ?, ?, ?, 0)
                """,
                (merchant_group_id, uid, MERCHANT_GROUP_NAME, max_group_order + 1, now, now),
            )

    # 2. Load existing active tags for this user
    existing_tags = {}
    for tag_id, tag_group_id, name, display_order in cur.execute(
        "SELECT tag_id, tag_group_id, name, display_order FROM transaction_tag "
        "WHERE uid = ? AND deleted = 0",
        (uid,),
    ).fetchall():
        existing_tags[name] = (tag_id, tag_group_id, display_order)

    max_merchant_order = cur.execute(
        "SELECT COALESCE(MAX(display_order), 0) FROM transaction_tag "
        "WHERE uid = ? AND deleted = 0 AND tag_group_id = ?",
        (uid, merchant_group_id),
    ).fetchone()[0]

    merchant_tag_ids: dict[str, int] = {}
    created_tags = 0
    moved_tags = []
    skipped_existing_merchants = 0

    for name, _freq in merchants:
        if name in existing_tags:
            tag_id, old_group_id, _old_order = existing_tags[name]
            merchant_tag_ids[name] = tag_id
            if old_group_id == merchant_group_id:
                skipped_existing_merchants += 1
            else:
                max_merchant_order += 1
                moved_tags.append((name, tag_id, old_group_id))
                if not dry_run:
                    cur.execute(
                        "UPDATE transaction_tag "
                        "SET tag_group_id = ?, display_order = ?, updated_unix_time = ? "
                        "WHERE tag_id = ? AND uid = ?",
                        (merchant_group_id, max_merchant_order, now, tag_id, uid),
                    )
        else:
            max_merchant_order += 1
            new_tag_id = uuid_gen.next_id(UUID_TYPE_TAG)
            merchant_tag_ids[name] = new_tag_id
            created_tags += 1
            if not dry_run:
                cur.execute(
                    """
                    INSERT INTO transaction_tag
                        (tag_id, uid, deleted, tag_group_id, name, display_order, hidden,
                         created_unix_time, updated_unix_time, deleted_unix_time)
                    VALUES (?, ?, 0, ?, ?, ?, 0, ?, ?, 0)
                    """,
                    (new_tag_id, uid, merchant_group_id, name, max_merchant_order, now, now),
                )

    print(f"[Merchants] Created: {created_tags}, Already in '{MERCHANT_GROUP_NAME}': {skipped_existing_merchants}, Moved from other group: {len(moved_tags)}")
    if moved_tags:
        print(f"            Moved tags: {[m[0] for m in moved_tags]}")

    # 3. Load existing (transaction_id, tag_id) pairs to guarantee idempotency
    existing_links = set(
        cur.execute(
            "SELECT transaction_id, tag_id FROM transaction_tag_index "
            "WHERE uid = ? AND deleted = 0",
            (uid,),
        ).fetchall()
    )

    # 4. Scan all active transactions for `[<merchant_name>]` in comment
    txs = cur.execute(
        'SELECT transaction_id, transaction_time, comment FROM "transaction" '
        "WHERE uid = ? AND deleted = 0",
        (uid,),
    ).fetchall()

    matched_tx_count = 0
    inserted_links = 0
    skipped_existing_links = 0
    matched_merchants = collections.Counter()

    new_index_rows = []
    for tx_id, tx_time, comment in txs:
        if not comment:
            continue
        found = []
        for raw_m in BRACKET_RE.findall(comment):
            m = raw_m if raw_m in merchant_tag_ids else raw_m.strip()
            if m in merchant_tag_ids and m not in found:
                found.append(m)
        if not found:
            continue

        matched_tx_count += 1
        for m in found:
            tag_id = merchant_tag_ids[m]
            if (tx_id, tag_id) in existing_links:
                skipped_existing_links += 1
                continue
            existing_links.add((tx_id, tag_id))
            matched_merchants[m] += 1
            inserted_links += 1
            new_index_rows.append(
                (
                    uuid_gen.next_id(UUID_TYPE_TAG_INDEX),
                    uid,
                    0,
                    tx_time,
                    tag_id,
                    tx_id,
                    now,
                    now,
                    0,
                )
            )

    if not dry_run and new_index_rows:
        cur.executemany(
            """
            INSERT INTO transaction_tag_index
                (tag_index_id, uid, deleted, transaction_time, tag_id, transaction_id,
                 created_unix_time, updated_unix_time, deleted_unix_time)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
            """,
            new_index_rows,
        )

    if not dry_run:
        conn.commit()
    conn.close()

    print(f"[Transactions] Scanned: {len(txs)}, Matched '[merchant]': {matched_tx_count}")
    print(f"[TagIndexes]   Inserted: {inserted_links}, Already linked (skipped): {skipped_existing_links}")
    if matched_merchants:
        print(f"[Top 10 Matched] {matched_merchants.most_common(10)}")
    print("-" * 60)
    print("DONE." if not dry_run else "DRY-RUN COMPLETE (no changes written).")


def main() -> int:
    parser = argparse.ArgumentParser(description="Migrate MOZE merchants into ezBookkeeping SQLite DB.")
    parser.add_argument("--db", required=True, help="Path to ezbookkeeping.db")
    src = parser.add_mutually_exclusive_group(required=True)
    src.add_argument("--csv", help="Path to MOZE CSV export containing '商家' column")
    src.add_argument("--merchants", help="Path to newline-separated merchant names text file")
    parser.add_argument("--username", default=None, help="Target ezBookkeeping username (optional if only 1 user)")
    parser.add_argument("--dry-run", action="store_true", help="Preview changes without modifying the database")
    args = parser.parse_args()

    merchants = load_merchants_from_csv(args.csv) if args.csv else load_merchants_from_txt(args.merchants)
    migrate(args.db, merchants, args.username, args.dry_run)
    return 0


if __name__ == "__main__":
    sys.exit(main())
