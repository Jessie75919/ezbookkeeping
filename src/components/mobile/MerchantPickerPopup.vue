<template>
    <f7-popup class="moze-merchant-popup"
              :opened="show"
              @popup:opened="onPopupOpened"
              @popup:closed="onPopupClosed">
        <div class="moze-merchant-popup-inner" v-if="isPopupMounted">
            <!-- Header -->
            <div class="moze-merchant-header">
                <button type="button"
                        class="moze-merchant-circle-btn"
                        :aria-label="tt('Close')"
                        @click="isSorting ? cancelSort() : close()">
                    <f7-icon f7="xmark"></f7-icon>
                </button>
                <div class="moze-merchant-title">{{ isSorting ? '排序商家' : '商家' }}</div>
                <div class="moze-merchant-header-actions">
                    <template v-if="!isSorting">
                        <button type="button"
                                class="moze-merchant-circle-btn"
                                :class="{ 'disabled': visibleMerchants.length < 2 }"
                                :disabled="visibleMerchants.length < 2"
                                aria-label="排序商家"
                                @click="startSort">
                            <f7-icon f7="arrow_up_arrow_down"></f7-icon>
                        </button>
                        <button type="button"
                                class="moze-merchant-circle-btn"
                                aria-label="新增商家"
                                @click="focusSearchInput">
                            <f7-icon f7="plus"></f7-icon>
                        </button>
                    </template>
                    <template v-else>
                        <button type="button"
                                class="moze-merchant-circle-btn moze-merchant-confirm-btn"
                                :class="{ 'disabled': savingOrder }"
                                :disabled="savingOrder"
                                :aria-label="tt('Save')"
                                @click="saveSortOrder">
                            <f7-icon f7="checkmark"></f7-icon>
                        </button>
                    </template>
                </div>
            </div>

            <!-- Search / Quick-Add Bar (Normal Mode) -->
            <div class="moze-merchant-search-wrap" v-if="!isSorting">
                <div class="moze-merchant-search-box">
                    <f7-icon f7="search" class="moze-merchant-search-icon"></f7-icon>
                    <input ref="searchInputRef"
                           type="text"
                           class="moze-merchant-search-input"
                           placeholder="搜尋或輸入新商家名稱"
                           v-model="searchKeyword"
                           @keyup.enter="onSearchEnter" />
                    <button type="button"
                            class="moze-merchant-search-clear"
                            v-if="searchKeyword"
                            @click="searchKeyword = ''">
                        <f7-icon f7="xmark_circle_fill"></f7-icon>
                    </button>
                </div>
            </div>

            <!-- Sort Toolbar (Sort Mode) -->
            <div class="moze-merchant-sort-toolbar" v-else>
                <span class="moze-merchant-sort-hint">點擊箭頭調整顯示順序</span>
                <div class="moze-merchant-sort-quick-btns">
                    <button type="button" class="moze-merchant-sort-pill" @click="quickSortByName(false)">A→Z</button>
                    <button type="button" class="moze-merchant-sort-pill" @click="quickSortByName(true)">Z→A</button>
                </div>
            </div>

            <!-- Scrollable List -->
            <div class="moze-merchant-list" @scroll.passive="onListScroll">
                <!-- Quick Add Row when search keyword doesn't match an existing merchant -->
                <button type="button"
                        class="moze-merchant-quick-add-row"
                        :disabled="creatingMerchant"
                        v-if="!isSorting && canQuickCreate"
                        @click="createAndSelectMerchant(trimmedKeyword)">
                    <span class="moze-merchant-icon-circle moze-merchant-add-circle">
                        <f7-preloader :size="18" v-if="creatingMerchant" />
                        <f7-icon f7="plus" v-else></f7-icon>
                    </span>
                    <span class="moze-merchant-quick-add-text">新增商家「{{ trimmedKeyword }}」</span>
                </button>

                <!-- Clear selection option -->
                <div class="moze-merchant-row moze-merchant-clear-row"
                     v-if="!isSorting && modelValue && !trimmedKeyword"
                     @click="selectMerchant('')">
                    <span class="moze-merchant-icon-circle moze-merchant-clear-circle">
                        <f7-icon f7="nosign"></f7-icon>
                    </span>
                    <span class="moze-merchant-name moze-merchant-muted-name">清除已選商家</span>
                </div>

                <!-- Normal Mode Rows -->
                <template v-if="!isSorting">
                    <div class="moze-merchant-recommendation-heading" v-if="!trimmedKeyword && recommendedMerchants.length">
                        {{ tt('Suggested for this category') }}
                    </div>
                    <div class="moze-merchant-row"
                         :class="{ 'selected': merchant.id === modelValue }"
                         :key="merchant.id"
                         v-for="merchant in displayedFilteredMerchants"
                         @click="selectMerchant(merchant.id)">
                        <span class="moze-merchant-icon-circle">
                            <f7-icon f7="bag"></f7-icon>
                        </span>
                        <span class="moze-merchant-name">{{ merchant.name }}</span>
                        <f7-icon f7="checkmark" class="moze-merchant-check-icon" v-if="merchant.id === modelValue"></f7-icon>
                    </div>
                </template>

                <!-- Sort Mode Rows -->
                <template v-else>
                    <div class="moze-merchant-row moze-merchant-sort-row"
                         :key="merchant.id"
                         v-for="(merchant, idx) in displayedSortableMerchants">
                        <span class="moze-merchant-order-num">{{ idx + 1 }}</span>
                        <span class="moze-merchant-name">{{ merchant.name }}</span>
                        <div class="moze-merchant-move-btns">
                            <button type="button"
                                    class="moze-merchant-move-btn"
                                    :disabled="idx === 0"
                                    aria-label="置頂"
                                    @click="moveMerchant(merchant, idx, 0)">
                                <f7-icon f7="arrow_up_to_line"></f7-icon>
                            </button>
                            <button type="button"
                                    class="moze-merchant-move-btn"
                                    :disabled="idx === 0"
                                    aria-label="上移"
                                    @click="moveMerchant(merchant, idx, idx - 1)">
                                <f7-icon f7="chevron_up"></f7-icon>
                            </button>
                            <button type="button"
                                    class="moze-merchant-move-btn"
                                    :disabled="idx === visibleMerchants.length - 1"
                                    aria-label="下移"
                                    @click="moveMerchant(merchant, idx, idx + 1)">
                                <f7-icon f7="chevron_down"></f7-icon>
                            </button>
                        </div>
                    </div>
                </template>

                <button type="button"
                        class="moze-merchant-load-more-btn"
                        v-if="hasMoreMerchants"
                        @click="loadMoreMerchants">
                    顯示更多商家（還有 {{ remainingMerchantsCount }} 筆）
                </button>

                <div class="moze-merchant-empty" v-if="!isSorting && filteredMerchants.length === 0 && !canQuickCreate">
                    尚未建立商家，請在上方輸入名稱新增
                </div>
            </div>
        </div>
    </f7-popup>
</template>

<script lang="ts">
export const MERCHANT_TAG_GROUP_NAME = '商家';
</script>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

import { TransactionTag } from '@/models/transaction_tag.ts';
import { TransactionTagGroup } from '@/models/transaction_tag_group.ts';

const props = defineProps<{
    show: boolean;
    modelValue: string;
    recommendedMerchantIds?: readonly string[];
}>();

const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'update:modelValue', value: string): void;
}>();

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();
const transactionTagsStore = useTransactionTagsStore();

const MERCHANT_PAGE_SIZE = 60;

const isPopupMounted = ref<boolean>(props.show);
const displayLimit = ref<number>(MERCHANT_PAGE_SIZE);
const searchInputRef = ref<HTMLInputElement | null>(null);
const searchKeyword = ref<string>('');
const isSorting = ref<boolean>(false);
const orderModified = ref<boolean>(false);
const savingOrder = ref<boolean>(false);
const creatingMerchant = ref<boolean>(false);

watch(() => props.show, (newVal) => {
    if (newVal) {
        isPopupMounted.value = true;
        displayLimit.value = MERCHANT_PAGE_SIZE;
    }
});

watch(searchKeyword, () => {
    displayLimit.value = MERCHANT_PAGE_SIZE;
});

watch(isSorting, () => {
    displayLimit.value = MERCHANT_PAGE_SIZE;
});

const trimmedKeyword = computed<string>(() => searchKeyword.value.trim());

const merchantGroup = computed<TransactionTagGroup | undefined>(() => {
    return transactionTagsStore.allTransactionTagGroups.find(
        group => group.name === MERCHANT_TAG_GROUP_NAME || group.name.toLowerCase() === 'merchant'
    );
});

const allMerchantsInGroup = computed<TransactionTag[]>(() => {
    const group = merchantGroup.value;
    if (!group) {
        return [];
    }

    return transactionTagsStore.allTransactionTagsByGroupMap[group.id] ?? [];
});

const visibleMerchants = computed<TransactionTag[]>(() => {
    return allMerchantsInGroup.value.filter(tag => !tag.hidden);
});

const recommendedMerchants = computed<TransactionTag[]>(() => {
    if (!props.recommendedMerchantIds?.length) {
        return [];
    }

    const merchants = new Map(visibleMerchants.value.map(tag => [tag.id, tag]));
    return props.recommendedMerchantIds.flatMap(id => {
        const merchant = merchants.get(id);
        return merchant ? [merchant] : [];
    });
});

const filteredMerchants = computed<TransactionTag[]>(() => {
    const q = trimmedKeyword.value.toLowerCase();
    if (q) {
        return visibleMerchants.value.filter(tag => tag.name.toLowerCase().includes(q));
    }

    if (!recommendedMerchants.value.length) {
        return visibleMerchants.value;
    }

    const recommendedIds = new Set(recommendedMerchants.value.map(tag => tag.id));
    return [...recommendedMerchants.value, ...visibleMerchants.value.filter(tag => !recommendedIds.has(tag.id))];
});

const displayedFilteredMerchants = computed<TransactionTag[]>(() => {
    return filteredMerchants.value.slice(0, displayLimit.value);
});

const displayedSortableMerchants = computed<TransactionTag[]>(() => {
    return visibleMerchants.value.slice(0, displayLimit.value);
});

const hasMoreMerchants = computed<boolean>(() => {
    const total = isSorting.value ? visibleMerchants.value.length : filteredMerchants.value.length;
    return total > displayLimit.value;
});

const remainingMerchantsCount = computed<number>(() => {
    const total = isSorting.value ? visibleMerchants.value.length : filteredMerchants.value.length;
    return Math.max(0, total - displayLimit.value);
});

function loadMoreMerchants(): void {
    displayLimit.value += MERCHANT_PAGE_SIZE;
}

function onListScroll(event: Event): void {
    if (!hasMoreMerchants.value) {
        return;
    }
    const el = event.target as HTMLElement | null;
    if (!el) {
        return;
    }
    if (el.scrollTop + el.clientHeight >= el.scrollHeight - 200) {
        displayLimit.value += MERCHANT_PAGE_SIZE;
    }
}

const canQuickCreate = computed<boolean>(() => {
    const name = trimmedKeyword.value;
    if (!name) {
        return false;
    }

    const lower = name.toLowerCase();
    return !allMerchantsInGroup.value.some(tag => tag.name.toLowerCase() === lower);
});

function focusSearchInput(): void {
    nextTick(() => {
        searchInputRef.value?.focus();
    });
}

async function ensureMerchantGroupId(): Promise<string> {
    if (merchantGroup.value) {
        return merchantGroup.value.id;
    }

    const newGroup = TransactionTagGroup.createNewTagGroup(MERCHANT_TAG_GROUP_NAME);
    const savedGroup = await transactionTagsStore.saveTagGroup({ tagGroup: newGroup });
    return savedGroup.id;
}

async function createAndSelectMerchant(name: string): Promise<void> {
    const cleanName = name.trim();
    if (!cleanName || creatingMerchant.value) {
        return;
    }

    creatingMerchant.value = true;
    try {
        const groupId = await ensureMerchantGroupId();
        const newTag = TransactionTag.createNewTag(cleanName, groupId);
        const savedTag = await transactionTagsStore.saveTag({ tag: newTag });
        emit('update:modelValue', savedTag.id);
        close();
    } catch (error: unknown) {
        const err = error as { message?: string; processed?: boolean };
        if (!err.processed) {
            showToast(err.message || String(error));
        }
    } finally {
        creatingMerchant.value = false;
    }
}

function onSearchEnter(): void {
    if (canQuickCreate.value) {
        createAndSelectMerchant(trimmedKeyword.value);
    } else if (filteredMerchants.value.length === 1 && filteredMerchants.value[0]) {
        selectMerchant(filteredMerchants.value[0].id);
    }
}

function selectMerchant(merchantId: string): void {
    emit('update:modelValue', merchantId);
    close();
}

function startSort(): void {
    isSorting.value = true;
    orderModified.value = false;
    searchKeyword.value = '';
}

function cancelSort(): void {
    isSorting.value = false;
    if (orderModified.value) {
        transactionTagsStore.loadAllTags({ force: true });
        orderModified.value = false;
    }
}

function moveMerchant(merchant: TransactionTag, visibleFromIdx: number, visibleToIdx: number): void {
    if (visibleFromIdx === visibleToIdx || visibleToIdx < 0 || visibleToIdx >= visibleMerchants.value.length) {
        return;
    }

    const targetMerchant = visibleMerchants.value[visibleToIdx];
    if (!targetMerchant) {
        return;
    }

    const rawList = allMerchantsInGroup.value;
    const rawFrom = rawList.findIndex(t => t.id === merchant.id);
    const rawTo = rawList.findIndex(t => t.id === targetMerchant.id);
    if (rawFrom < 0 || rawTo < 0) {
        return;
    }

    transactionTagsStore.changeTagDisplayOrder({
        tagId: merchant.id,
        from: rawFrom,
        to: rawTo
    }).then(() => {
        orderModified.value = true;
    }).catch(error => {
        showToast(error.message || error);
    });
}

function quickSortByName(desc: boolean): void {
    const group = merchantGroup.value;
    if (!group) {
        return;
    }

    if (transactionTagsStore.sortTagDisplayOrderByTagName(group.id, desc)) {
        orderModified.value = true;
    }
}

async function saveSortOrder(): Promise<void> {
    const group = merchantGroup.value;
    if (!group || !orderModified.value) {
        isSorting.value = false;
        return;
    }

    savingOrder.value = true;
    try {
        await transactionTagsStore.updateTagDisplayOrders(group.id);
        orderModified.value = false;
        isSorting.value = false;
    } catch (error: unknown) {
        const err = error as { message?: string; processed?: boolean };
        if (!err.processed) {
            showToast(err.message || String(error));
        }
    } finally {
        savingOrder.value = false;
    }
}

function onPopupOpened(): void {
    transactionTagsStore.loadAllTagGroups({ force: false });
    transactionTagsStore.loadAllTags({ force: false });
}

function close(): void {
    emit('update:show', false);
}

function onPopupClosed(): void {
    if (isSorting.value && orderModified.value) {
        transactionTagsStore.loadAllTags({ force: true });
    }
    isSorting.value = false;
    orderModified.value = false;
    searchKeyword.value = '';
    displayLimit.value = MERCHANT_PAGE_SIZE;
    isPopupMounted.value = false;
    if (props.show) {
        emit('update:show', false);
    }
}
</script>

<style>
.moze-merchant-popup {
    --moze-m-bg: #f4f6fa;
    --moze-m-surface: #ffffff;
    --moze-m-input-bg: #e7edf5;
    --moze-m-border: rgba(20, 32, 51, 0.1);
    --moze-m-text: #1c2430;
    --moze-m-muted: #7b8799;
    --moze-m-accent: #4aa3df;
}

.dark .moze-merchant-popup {
    --moze-m-bg: #18212f;
    --moze-m-surface: #1e293b;
    --moze-m-input-bg: #263449;
    --moze-m-border: rgba(255, 255, 255, 0.09);
    --moze-m-text: #f3f6fb;
    --moze-m-muted: #8294ad;
    --moze-m-accent: #4aa3df;
}

.moze-merchant-popup-inner {
    display: flex;
    flex-direction: column;
    height: 100%;
    background-color: var(--moze-m-bg);
    color: var(--moze-m-text);
    padding-top: env(safe-area-inset-top, 0px);
    box-sizing: border-box;
}

.moze-merchant-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px 8px;
    flex-shrink: 0;
}

.moze-merchant-title {
    font-size: 17px;
    font-weight: 600;
    color: var(--moze-m-text);
}

.moze-merchant-header-actions {
    display: flex;
    align-items: center;
    gap: 8px;
}

.moze-merchant-circle-btn {
    appearance: none;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    border: 1px solid var(--moze-m-border);
    background-color: var(--moze-m-surface);
    color: var(--moze-m-text);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    padding: 0;
    flex-shrink: 0;
}

.moze-merchant-circle-btn.disabled,
.moze-merchant-circle-btn:disabled {
    opacity: 0.4;
    cursor: default;
}

.moze-merchant-circle-btn .icon {
    font-size: 17px;
}

.moze-merchant-confirm-btn {
    background-color: var(--moze-m-accent);
    border-color: var(--moze-m-accent);
    color: #ffffff;
}

.moze-merchant-search-wrap {
    padding: 4px 16px 10px;
    flex-shrink: 0;
}

.moze-merchant-search-box {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 38px;
    padding: 0 12px;
    border-radius: 12px;
    background-color: var(--moze-m-input-bg);
}

.moze-merchant-search-icon {
    font-size: 16px;
    color: var(--moze-m-muted);
    flex-shrink: 0;
}

.moze-merchant-search-input {
    flex: 1 1 0%;
    width: 100%;
    min-width: 0;
    height: 100%;
    border: none;
    outline: none;
    background: transparent;
    color: var(--moze-m-text);
    font-size: 16px;
}

.moze-merchant-search-input::placeholder {
    color: var(--moze-m-muted);
}

.moze-merchant-search-clear {
    appearance: none;
    width: auto;
    border: none;
    background: transparent;
    color: var(--moze-m-muted);
    padding: 0;
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-merchant-search-clear .icon {
    font-size: 16px;
}

.moze-merchant-sort-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 4px 16px 10px;
    flex-shrink: 0;
}

.moze-merchant-sort-hint {
    font-size: 13px;
    color: var(--moze-m-muted);
}

.moze-merchant-sort-quick-btns {
    display: flex;
    align-items: center;
    gap: 6px;
}

.moze-merchant-sort-pill {
    appearance: none;
    width: auto;
    border: 1px solid var(--moze-m-border);
    background-color: var(--moze-m-surface);
    color: var(--moze-m-text);
    border-radius: 999px;
    padding: 4px 10px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
}

.moze-merchant-list {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
    padding: 0 16px calc(16px + env(safe-area-inset-bottom, 0px));
}

.moze-merchant-recommendation-heading {
    padding: 8px 8px 4px;
    color: var(--moze-m-text);
    font-size: 13px;
    font-weight: 600;
}

.moze-merchant-quick-add-row {
    appearance: none;
    width: 100%;
    border: 1px dashed rgba(74, 163, 223, 0.55);
    background-color: rgba(74, 163, 223, 0.1);
    color: var(--moze-m-accent);
    border-radius: 12px;
    padding: 10px 12px;
    margin-bottom: 8px;
    display: flex;
    align-items: center;
    gap: 12px;
    cursor: pointer;
    text-align: left;
    box-sizing: border-box;
}

.moze-merchant-quick-add-text {
    font-size: 15px;
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.moze-merchant-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 8px;
    border-radius: 12px;
    border-bottom: 1px solid var(--moze-m-border);
    cursor: pointer;
    transition: background-color 0.12s ease;
}

.moze-merchant-row:active,
.moze-merchant-row.selected {
    background-color: rgba(74, 163, 223, 0.14);
}

.moze-merchant-sort-row {
    cursor: default;
}

.moze-merchant-icon-circle {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background-color: var(--moze-m-input-bg);
    color: var(--moze-m-text);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
}

.moze-merchant-icon-circle .icon {
    font-size: 17px;
}

.moze-merchant-add-circle {
    background-color: var(--moze-m-accent);
    color: #ffffff;
}

.moze-merchant-clear-circle {
    color: var(--moze-m-muted);
}

.moze-merchant-order-num {
    width: 24px;
    text-align: center;
    font-size: 13px;
    font-weight: 600;
    color: var(--moze-m-muted);
    flex-shrink: 0;
}

.moze-merchant-name {
    flex: 1 1 auto;
    min-width: 0;
    font-size: 15.5px;
    font-weight: 500;
    color: var(--moze-m-text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.moze-merchant-muted-name {
    color: var(--moze-m-muted);
    font-weight: 400;
}

.moze-merchant-check-icon {
    font-size: 18px;
    color: var(--moze-m-accent);
    flex-shrink: 0;
}

.moze-merchant-move-btns {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
}

.moze-merchant-move-btn {
    appearance: none;
    width: 32px;
    height: 32px;
    border-radius: 8px;
    border: 1px solid var(--moze-m-border);
    background-color: var(--moze-m-surface);
    color: var(--moze-m-text);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    cursor: pointer;
}

.moze-merchant-move-btn:disabled {
    opacity: 0.3;
    cursor: default;
}

.moze-merchant-move-btn .icon {
    font-size: 15px;
}

.moze-merchant-load-more-btn {
    width: 100%;
    margin-top: 8px;
    padding: 12px 16px;
    border-radius: 12px;
    border: 1px dashed var(--moze-m-border);
    background-color: var(--moze-m-surface);
    color: var(--moze-m-accent);
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
}

.moze-merchant-empty {
    text-align: center;
    padding: 40px 16px;
    color: var(--moze-m-muted);
    font-size: 14px;
}
</style>
