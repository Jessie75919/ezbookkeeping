<template>
    <f7-popup class="moze-account-popup"
              :opened="show"
              @popup:closed="onPopupClosed">
        <div class="moze-account-popup-inner" v-if="isPopupMounted">
            <!-- Header -->
            <div class="moze-account-header">
                <button type="button" class="moze-account-circle-btn" :aria-label="tt('Close')" @click="close">
                    <f7-icon f7="xmark"></f7-icon>
                </button>
                <div class="moze-account-title">{{ title || tt('Account') }}</div>
                <button type="button" class="moze-account-circle-btn" :aria-label="tt('Add Account')" @click="onAddAccount">
                    <f7-icon f7="plus"></f7-icon>
                </button>
            </div>

            <!-- Search Bar -->
            <div class="moze-account-search-wrap">
                <div class="moze-account-search-box">
                    <f7-icon f7="search" class="moze-account-search-icon"></f7-icon>
                    <input type="text"
                           class="moze-account-search-input"
                           :placeholder="tt('Search')"
                           v-model="searchKeyword" />
                    <button type="button"
                            class="moze-account-search-clear"
                            v-if="searchKeyword"
                            @click="searchKeyword = ''">
                        <f7-icon f7="xmark_circle_fill"></f7-icon>
                    </button>
                </div>
            </div>

            <!-- Scrollable List -->
            <div class="moze-account-list">
                <!-- Pinned Accounts -->
                <div class="moze-account-pinned-section" v-if="pinnedAccountRows.length > 0">
                    <div class="moze-account-row"
                         :class="{ 'selected': row.id === modelValue }"
                         :key="'pin-' + row.id"
                         v-for="row in pinnedAccountRows"
                         @click="selectAccount(row.id)">
                        <span class="moze-account-icon-circle" :style="getCircleStyle(row.color)">
                            <ItemIcon icon-type="account" :icon-id="row.icon" color="ffffff" class="moze-account-glyph" />
                        </span>
                        <div class="moze-account-name-wrap">
                            <span class="moze-account-name">{{ row.name }}</span>
                        </div>
                        <span class="moze-account-balance" :class="row.balanceClass">{{ row.displayBalance }}</span>
                        <button type="button"
                                class="moze-account-pin-btn pinned"
                                :aria-label="tt('Unpin')"
                                @click.stop="togglePin(row.id)">
                            <f7-icon f7="pin_fill"></f7-icon>
                        </button>
                    </div>
                </div>

                <!-- Categorized Account Groups -->
                <div class="moze-account-group" :key="group.category.type" v-for="group in accountGroups">
                    <div class="moze-account-group-header" @click="toggleGroup(group.category.type)">
                        <div class="moze-account-group-left">
                            <span class="moze-account-group-toggle">{{ isGroupExpanded(group.category.type) ? '−' : '+' }}</span>
                            <span class="moze-account-group-name">{{ tt(group.category.name) }} ({{ group.rows.length }})</span>
                        </div>
                        <span class="moze-account-group-total">{{ group.displayTotal }}</span>
                    </div>

                    <div class="moze-account-group-rows" v-if="isGroupExpanded(group.category.type)">
                        <div class="moze-account-row"
                             :class="{ 'selected': row.id === modelValue }"
                             :key="row.id"
                             v-for="row in group.rows"
                             @click="selectAccount(row.id)">
                            <span class="moze-account-icon-circle" :style="getCircleStyle(row.color)">
                                <ItemIcon icon-type="account" :icon-id="row.icon" color="ffffff" class="moze-account-glyph" />
                            </span>
                            <div class="moze-account-name-wrap">
                                <span class="moze-account-name">{{ row.name }}</span>
                            </div>
                            <span class="moze-account-balance" :class="row.balanceClass">{{ row.displayBalance }}</span>
                            <button type="button"
                                    class="moze-account-pin-btn"
                                    :class="{ 'pinned': isPinned(row.id) }"
                                    :aria-label="isPinned(row.id) ? tt('Unpin') : tt('Pin')"
                                    @click.stop="togglePin(row.id)">
                                <f7-icon :f7="isPinned(row.id) ? 'pin_fill' : 'pin'"></f7-icon>
                            </button>
                        </div>
                    </div>
                </div>

                <div class="moze-account-empty" v-if="accountGroups.length === 0 && pinnedAccountRows.length === 0">
                    {{ tt('No available account') }}
                </div>
            </div>
        </div>
    </f7-popup>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';

import { AccountCategory, AccountType } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';
import { isDefined, isString } from '@/lib/common.ts';
import { isBigDecimal } from '@/lib/numeral.ts';

interface AccountDisplayRow {
    id: string;
    name: string;
    icon: string;
    color: string;
    currency: string;
    displayBalance: string;
    balanceClass: string;
}

interface AccountGroupItem {
    category: AccountCategory;
    rows: AccountDisplayRow[];
    displayTotal: string;
}

const PINNED_STORAGE_KEY = 'ebk_moze_pinned_accounts_v1';

const props = defineProps<{
    show: boolean;
    modelValue: string;
    title?: string;
}>();

const isPopupMounted = ref<boolean>(props.show);

watch(() => props.show, (newVal) => {
    if (newVal) {
        isPopupMounted.value = true;
    }
});

const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'update:modelValue', value: string): void;
    (e: 'add-account'): void;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
const settingsStore = useSettingsStore();
const userStore = useUserStore();
const accountsStore = useAccountsStore();

const searchKeyword = ref<string>('');
const collapsedCategories = ref<Record<number, boolean>>({});
const pinnedAccountIds = ref<string[]>(loadPinnedAccounts());

function loadPinnedAccounts(): string[] {
    try {
        const raw = localStorage.getItem(PINNED_STORAGE_KEY);
        if (!raw) {
            return [];
        }
        const parsed = JSON.parse(raw);
        return Array.isArray(parsed) ? parsed.filter((id): id is string => typeof id === 'string') : [];
    } catch {
        return [];
    }
}

function savePinnedAccounts(ids: string[]): void {
    try {
        localStorage.setItem(PINNED_STORAGE_KEY, JSON.stringify(ids));
    } catch {
        // ignore storage errors
    }
}

function isPinned(accountId: string): boolean {
    return pinnedAccountIds.value.includes(accountId);
}

function togglePin(accountId: string): void {
    if (isPinned(accountId)) {
        pinnedAccountIds.value = pinnedAccountIds.value.filter(id => id !== accountId);
    } else {
        pinnedAccountIds.value = [accountId, ...pinnedAccountIds.value];
    }
    savePinnedAccounts(pinnedAccountIds.value);
}

const showAccountBalance = computed<boolean>(() => settingsStore.appSettings.showAccountBalance);
const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

function buildDisplayRow(account: Account, parentAccount?: Account): AccountDisplayRow {
    const isLiability = (parentAccount?.isLiability ?? account.isLiability);
    let displayBalance = '';
    let balanceClass = 'balance-neutral';

    const balance = accountsStore.getAccountBalance(showAccountBalance.value, account);

    if (isBigDecimal(balance) || isString(balance)) {
        displayBalance = formatAmountToLocalizedNumeralsWithCurrency(balance, account.currency);
    }

    const numericBalance = parseFloat(account.balance || '0');
    if (numericBalance < 0 || (isLiability && numericBalance !== 0)) {
        balanceClass = 'balance-negative';
    } else if (numericBalance > 0) {
        balanceClass = 'balance-positive';
    }

    return {
        id: account.id,
        name: account.name,
        icon: account.icon || parentAccount?.icon || '1',
        color: account.color || parentAccount?.color || '007aff',
        currency: account.currency,
        displayBalance,
        balanceClass
    };
}

function matchesSearch(row: AccountDisplayRow): boolean {
    const q = searchKeyword.value.trim().toLowerCase();
    if (!q) {
        return true;
    }

    return row.name.toLowerCase().includes(q) || row.currency.toLowerCase().includes(q);
}

const allFlatRowsMap = computed<Record<string, AccountDisplayRow>>(() => {
    const map: Record<string, AccountDisplayRow> = {};
    const categorizedMap = accountsStore.allCategorizedAccountsMap;

    for (const category of AccountCategory.values(settingsStore.appSettings.accountCategoryOrders)) {
        const group = categorizedMap[category.type];
        if (!group || !group.accounts) {
            continue;
        }

        for (const acc of group.accounts) {
            if (acc.hidden) {
                continue;
            }

            if (acc.type === AccountType.SingleAccount.type) {
                map[acc.id] = buildDisplayRow(acc);
            } else if (acc.type === AccountType.MultiSubAccounts.type && acc.subAccounts) {
                for (const sub of acc.subAccounts) {
                    if (!sub.hidden) {
                        map[sub.id] = buildDisplayRow(sub, acc);
                    }
                }
            }
        }
    }

    return map;
});

const pinnedAccountRows = computed<AccountDisplayRow[]>(() => {
    const rows: AccountDisplayRow[] = [];
    for (const id of pinnedAccountIds.value) {
        const row = allFlatRowsMap.value[id];
        if (row && matchesSearch(row)) {
            rows.push(row);
        }
    }
    return rows;
});

const accountGroups = computed<AccountGroupItem[]>(() => {
    const groups: AccountGroupItem[] = [];
    const categorizedMap = accountsStore.allCategorizedAccountsMap;

    for (const category of AccountCategory.values(settingsStore.appSettings.accountCategoryOrders)) {
        const group = categorizedMap[category.type];
        if (!group || !group.accounts) {
            continue;
        }

        const rows: AccountDisplayRow[] = [];
        for (const acc of group.accounts) {
            if (acc.hidden) {
                continue;
            }

            if (acc.type === AccountType.SingleAccount.type) {
                const row = allFlatRowsMap.value[acc.id];
                if (row && matchesSearch(row)) {
                    rows.push(row);
                }
            } else if (acc.type === AccountType.MultiSubAccounts.type && acc.subAccounts) {
                for (const sub of acc.subAccounts) {
                    if (!sub.hidden) {
                        const row = allFlatRowsMap.value[sub.id];
                        if (row && matchesSearch(row)) {
                            rows.push(row);
                        }
                    }
                }
            }
        }

        if (rows.length === 0) {
            continue;
        }

        const totalBalance = accountsStore.getAccountCategoryTotalBalance(showAccountBalance.value, category, false);
        const displayTotal = isDefined(totalBalance)
            ? formatAmountToLocalizedNumeralsWithCurrency(totalBalance, defaultCurrency.value)
            : '';

        groups.push({
            category,
            rows,
            displayTotal
        });
    }

    return groups;
});

function isGroupExpanded(categoryType: number): boolean {
    if (searchKeyword.value.trim()) {
        return true;
    }

    return !collapsedCategories.value[categoryType];
}

function toggleGroup(categoryType: number): void {
    collapsedCategories.value = {
        ...collapsedCategories.value,
        [categoryType]: !collapsedCategories.value[categoryType]
    };
}

function getCircleStyle(color: string): Record<string, string> {
    const clean = (color || '007aff').replace(/^#/, '');
    return {
        backgroundColor: `#${clean}`
    };
}

function selectAccount(accountId: string): void {
    emit('update:modelValue', accountId);
    close();
}

function onAddAccount(): void {
    close();
    emit('add-account');
}

function close(): void {
    emit('update:show', false);
}

function onPopupClosed(): void {
    searchKeyword.value = '';
    isPopupMounted.value = false;
    emit('update:show', false);
}
</script>

<style>
.moze-account-popup {
    --moze-acc-bg: #f4f6fa;
    --moze-acc-surface: #ffffff;
    --moze-acc-input-bg: #e7edf5;
    --moze-acc-border: rgba(20, 32, 51, 0.1);
    --moze-acc-text: #1c2430;
    --moze-acc-muted: #7b8799;
    --moze-acc-pos: #2e9d5b;
    --moze-acc-neg: #e05565;
}

.dark .moze-account-popup {
    --moze-acc-bg: #18212f;
    --moze-acc-surface: #1e293b;
    --moze-acc-input-bg: #263449;
    --moze-acc-border: rgba(255, 255, 255, 0.09);
    --moze-acc-text: #f3f6fb;
    --moze-acc-muted: #8294ad;
    --moze-acc-pos: #7cd67c;
    --moze-acc-neg: #f06a7a;
}

.moze-account-popup-inner {
    display: flex;
    flex-direction: column;
    height: 100%;
    background-color: var(--moze-acc-bg);
    color: var(--moze-acc-text);
    padding-top: env(safe-area-inset-top, 0px);
    box-sizing: border-box;
}

.moze-account-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px 8px;
    flex-shrink: 0;
}

.moze-account-title {
    font-size: 17px;
    font-weight: 600;
    color: var(--moze-acc-text);
}

.moze-account-circle-btn {
    appearance: none;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    border: 1px solid var(--moze-acc-border);
    background-color: var(--moze-acc-surface);
    color: var(--moze-acc-text);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    padding: 0;
}

.moze-account-circle-btn .icon {
    font-size: 18px;
}

.moze-account-search-wrap {
    padding: 4px 16px 10px;
    flex-shrink: 0;
}

.moze-account-search-box {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 38px;
    padding: 0 12px;
    border-radius: 12px;
    background-color: var(--moze-acc-input-bg);
}

.moze-account-search-icon {
    font-size: 16px;
    color: var(--moze-acc-muted);
    flex-shrink: 0;
}

.moze-account-search-input {
    flex: 1 1 0%;
    width: 100%;
    min-width: 0;
    height: 100%;
    border: none;
    outline: none;
    background: transparent;
    color: var(--moze-acc-text);
    font-size: 16px;
}

.moze-account-search-input::placeholder {
    color: var(--moze-acc-muted);
}

.moze-account-search-clear {
    appearance: none;
    width: auto;
    border: none;
    background: transparent;
    color: var(--moze-acc-muted);
    padding: 0;
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-account-search-clear .icon {
    font-size: 16px;
}

.moze-account-list {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
    padding: 0 16px calc(16px + env(safe-area-inset-bottom, 0px));
}

.moze-account-pinned-section {
    margin-bottom: 6px;
    border-bottom: 1px solid var(--moze-acc-border);
    padding-bottom: 4px;
}

.moze-account-group {
    margin-bottom: 4px;
}

.moze-account-group-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 2px 8px;
    border-bottom: 1px solid var(--moze-acc-border);
    cursor: pointer;
    user-select: none;
}

.moze-account-group-left {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14.5px;
    font-weight: 600;
    color: var(--moze-acc-text);
}

.moze-account-group-toggle {
    display: inline-block;
    width: 14px;
    text-align: center;
    color: var(--moze-acc-muted);
    font-weight: 700;
}

.moze-account-group-total {
    font-size: 14.5px;
    font-weight: 500;
    color: var(--moze-acc-muted);
}

.moze-account-group-rows {
    padding: 4px 0;
}

.moze-account-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 9px 6px;
    border-radius: 12px;
    cursor: pointer;
    transition: background-color 0.12s ease;
}

.moze-account-row:active,
.moze-account-row.selected {
    background-color: rgba(74, 163, 223, 0.14);
}

.moze-account-icon-circle {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
}

.moze-account-glyph {
    --ebk-icon-font-size: 20px;
    font-size: 20px;
    color: #ffffff !important;
}

.moze-account-name-wrap {
    flex: 1 1 auto;
    min-width: 0;
}

.moze-account-name {
    display: block;
    font-size: 15.5px;
    font-weight: 500;
    color: var(--moze-acc-text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.moze-account-balance {
    font-size: 15px;
    font-weight: 600;
    flex-shrink: 0;
    white-space: nowrap;
}

.moze-account-balance.balance-positive {
    color: var(--moze-acc-pos);
}

.moze-account-balance.balance-negative {
    color: var(--moze-acc-neg);
}

.moze-account-balance.balance-neutral {
    color: var(--moze-acc-muted);
}

.moze-account-pin-btn {
    appearance: none;
    width: 26px;
    height: 26px;
    border-radius: 50%;
    border: 1px solid var(--moze-acc-border);
    background-color: transparent;
    color: var(--moze-acc-muted);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-account-pin-btn.pinned {
    border-color: rgba(74, 163, 223, 0.55);
    background-color: rgba(74, 163, 223, 0.18);
    color: #4aa3df;
}

.moze-account-pin-btn .icon {
    font-size: 12px;
}

.moze-account-empty {
    text-align: center;
    padding: 40px 16px;
    color: var(--moze-acc-muted);
    font-size: 14px;
}
</style>
