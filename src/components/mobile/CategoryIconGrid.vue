<template>
    <div class="moze-category-grid-wrapper">
        <!-- Inline Category Search Bar (when search is active) -->
        <div class="moze-category-search-bar" v-if="isSearchOpen">
            <div class="moze-category-search-box">
                <f7-icon f7="search" class="moze-category-search-icon"></f7-icon>
                <input ref="searchInputRef"
                       type="text"
                       class="moze-category-search-input"
                       :placeholder="searchPlaceholder"
                       v-model="searchKeyword"
                       @focus="$emit('search-focus')"
                       @blur="$emit('search-blur')" />
                <button type="button"
                        class="moze-category-search-clear"
                        v-if="searchKeyword"
                        @click="searchKeyword = ''">
                    <f7-icon f7="xmark_circle_fill"></f7-icon>
                </button>
            </div>
            <button type="button" class="moze-category-search-cancel" @click="closeSearch">
                {{ cancelLabel }}
            </button>
        </div>

        <!-- Search Results Grid (when search is active and user typed a keyword) -->
        <template v-if="isSearchOpen && trimmedSearchKeyword">
            <div class="moze-category-search-results" v-if="searchResultItems.length > 0">
                <button type="button"
                        class="moze-category-tile"
                        :class="{ 'selected': item.id === modelValue }"
                        :key="item.id"
                        v-for="item in searchResultItems"
                        @click="onSelectSearchResult(item)">
                    <span class="moze-category-circle" :style="getCircleStyle(item.color)">
                        <ItemIcon icon-type="category" :icon-id="item.icon" color="ffffff" class="moze-category-glyph" />
                    </span>
                    <span class="moze-category-label">{{ item.name }}</span>
                    <span class="moze-category-sublabel" v-if="item.parentName">{{ item.parentName }}</span>
                </button>
            </div>
            <div class="moze-category-search-empty" v-else>
                {{ noResultLabel }}
            </div>
        </template>

        <!-- Suggested flat mode (slot 1 = fixed Search button, followed by most frequent/recent subcategories) -->
        <template v-else-if="mode === 'suggested'">
            <div ref="scrollerRef" class="moze-category-grid-scroller" @scroll="onScroll">
                <div class="moze-category-grid-page" :key="pageIdx" v-for="(page, pageIdx) in suggestedPages">
                    <button type="button"
                            class="moze-category-tile moze-category-search-tile"
                            :class="{ 'selected': isSearchOpen }"
                            v-if="pageIdx === 0"
                            @click="openSearch">
                        <span class="moze-category-circle moze-category-search-circle">
                            <f7-icon f7="search" class="moze-category-add-icon"></f7-icon>
                        </span>
                        <span class="moze-category-label">{{ searchLabel }}</span>
                    </button>

                    <button type="button"
                            class="moze-category-tile"
                            :class="{ 'selected': item.id === modelValue }"
                            :key="item.id"
                            v-for="item in page"
                            @click="onSelectSuggested(item)">
                        <span class="moze-category-circle" :style="getCircleStyle(item.color)">
                            <ItemIcon icon-type="category" :icon-id="item.icon" color="ffffff" class="moze-category-glyph" />
                        </span>
                        <span class="moze-category-label">{{ item.name }}</span>
                    </button>
                </div>
            </div>

            <div class="moze-category-dots" v-if="suggestedPages.length > 1">
                <span class="moze-category-dot"
                      :class="{ 'active': activePage === idx }"
                      :key="idx"
                      v-for="(_, idx) in suggestedPages"></span>
            </div>
        </template>

        <!-- Hierarchy Level 2: Subcategories of activePrimaryCategory with "返回" at slot 1 and "+ 新增" at end -->
        <template v-else-if="activePrimaryCategory">
            <div ref="scrollerRef" class="moze-category-grid-scroller" @scroll="onScroll">
                <div class="moze-category-grid-page" :key="pageIdx" v-for="(page, pageIdx) in subCategoryPages">
                    <button type="button"
                            class="moze-category-tile moze-category-back-tile"
                            v-if="pageIdx === 0"
                            @click="onBackToPrimary">
                        <span class="moze-category-circle moze-category-back-circle" :style="getBackCircleStyle(activePrimaryCategory.color)">
                            <ItemIcon icon-type="category" :icon-id="activePrimaryCategory.icon" color="ffffff" class="moze-category-glyph moze-category-back-glyph" />
                            <span class="moze-category-back-badge">
                                <f7-icon f7="arrow_uturn_left"></f7-icon>
                            </span>
                        </span>
                        <span class="moze-category-label">{{ backLabel }}</span>
                    </button>

                    <template :key="entry.kind === 'add' ? 'add-sub' : entry.category.id" v-for="entry in page">
                        <button type="button"
                                class="moze-category-tile"
                                :class="{ 'selected': entry.category.id === modelValue }"
                                v-if="entry.kind === 'category'"
                                @click="onSelectSubCategory(entry.category.id)">
                            <span class="moze-category-circle" :style="getCircleStyle(entry.category.color || activePrimaryCategory.color)">
                                <ItemIcon icon-type="category" :icon-id="entry.category.icon || activePrimaryCategory.icon" color="ffffff" class="moze-category-glyph" />
                            </span>
                            <span class="moze-category-label">{{ entry.category.name }}</span>
                        </button>

                        <button type="button"
                                class="moze-category-tile moze-category-add-tile"
                                v-else
                                @click="onAddSubCategory(activePrimaryCategory)">
                            <span class="moze-category-circle moze-category-add-circle">
                                <f7-icon f7="plus" class="moze-category-add-icon"></f7-icon>
                            </span>
                            <span class="moze-category-label">{{ addLabel }}</span>
                        </button>
                    </template>
                </div>
            </div>

            <div class="moze-category-dots" v-if="subCategoryPages.length > 1">
                <span class="moze-category-dot"
                      :class="{ 'active': activePage === idx }"
                      :key="idx"
                      v-for="(_, idx) in subCategoryPages"></span>
            </div>
        </template>

        <!-- Hierarchy Level 1: Primary Categories (5x2 swipeable pages) with "+ 新增" at end -->
        <template v-else>
            <div ref="scrollerRef" class="moze-category-grid-scroller" @scroll="onScroll">
                <div class="moze-category-grid-page" :key="pageIdx" v-for="(page, pageIdx) in primaryCategoryPages">
                    <template :key="entry.kind === 'add' ? 'add-primary' : entry.category.id" v-for="entry in page">
                        <button type="button"
                                class="moze-category-tile"
                                :class="{ 'selected': entry.category.id === selectedPrimaryId }"
                                v-if="entry.kind === 'category'"
                                @click="onSelectPrimary(entry.category)">
                            <span class="moze-category-circle" :style="getCircleStyle(entry.category.color)">
                                <ItemIcon icon-type="category" :icon-id="entry.category.icon" color="ffffff" class="moze-category-glyph" />
                            </span>
                            <span class="moze-category-label">{{ entry.category.name }}</span>
                        </button>

                        <button type="button"
                                class="moze-category-tile moze-category-add-tile"
                                v-else
                                @click="onAddPrimaryCategory">
                            <span class="moze-category-circle moze-category-add-circle">
                                <f7-icon f7="plus" class="moze-category-add-icon"></f7-icon>
                            </span>
                            <span class="moze-category-label">{{ addLabel }}</span>
                        </button>
                    </template>
                </div>
            </div>

            <div class="moze-category-dots" v-if="primaryCategoryPages.length > 1">
                <span class="moze-category-dot"
                      :class="{ 'active': activePage === idx }"
                      :key="idx"
                      v-for="(_, idx) in primaryCategoryPages"></span>
            </div>
        </template>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue';
import type { TransactionCategory } from '@/models/transaction_category.ts';

export interface SuggestedCategoryTileItem {
    id: string;
    name: string;
    parentName: string;
    icon: string;
    color: string;
    type: number;
    score: number;
    originalIndex: number;
}

type HierarchyGridEntry =
    | { kind: 'category'; category: TransactionCategory }
    | { kind: 'add' };

const props = withDefaults(defineProps<{
    mode?: 'hierarchy' | 'suggested';
    categories?: TransactionCategory[];
    suggestedItems?: SuggestedCategoryTileItem[];
    modelValue: string;
    backLabel?: string;
    addLabel?: string;
    searchLabel?: string;
    searchPlaceholder?: string;
    cancelLabel?: string;
    noResultLabel?: string;
}>(), {
    mode: 'hierarchy',
    categories: () => [],
    suggestedItems: () => [],
    backLabel: '返回',
    addLabel: '新增',
    searchLabel: '搜尋',
    searchPlaceholder: '搜尋類別或子類別',
    cancelLabel: '取消',
    noResultLabel: '找不到符合的類別'
});

const emit = defineEmits<{
    (e: 'update:modelValue', value: string): void;
    (e: 'select-suggested', item: SuggestedCategoryTileItem): void;
    (e: 'add-subcategory', primaryCategory: TransactionCategory): void;
    (e: 'add-primary-category'): void;
    (e: 'search-focus'): void;
    (e: 'search-blur'): void;
}>();

const scrollerRef = ref<HTMLDivElement | null>(null);
const searchInputRef = ref<HTMLInputElement | null>(null);
const activePage = ref<number>(0);
const activePrimaryId = ref<string | null>(null);
const isSearchOpen = ref<boolean>(false);
const searchKeyword = ref<string>('');

const trimmedSearchKeyword = computed<string>(() => searchKeyword.value.trim().toLowerCase());

const searchResultItems = computed<SuggestedCategoryTileItem[]>(() => {
    const q = trimmedSearchKeyword.value;
    if (!q) {
        return [];
    }

    return props.suggestedItems.filter(item =>
        item.name.toLowerCase().includes(q) || item.parentName.toLowerCase().includes(q)
    ).slice(0, 30);
});

const visiblePrimaryCategories = computed<TransactionCategory[]>(() => {
    return props.categories.filter(cat => !cat.hidden);
});

const selectedPrimaryId = computed<string>(() => {
    if (!props.modelValue) {
        return '';
    }

    for (const primary of visiblePrimaryCategories.value) {
        if (primary.subCategories?.some(sub => sub.id === props.modelValue)) {
            return primary.id;
        }
    }

    return '';
});

const activePrimaryCategory = computed<TransactionCategory | null>(() => {
    if (!activePrimaryId.value) {
        return null;
    }

    return visiblePrimaryCategories.value.find(cat => cat.id === activePrimaryId.value) ?? null;
});

const primaryCategoryPages = computed<HierarchyGridEntry[][]>(() => {
    const entries: HierarchyGridEntry[] = visiblePrimaryCategories.value.map(category => ({
        kind: 'category',
        category
    }));
    entries.push({ kind: 'add' });

    const result: HierarchyGridEntry[][] = [];
    for (let i = 0; i < entries.length; i += 10) {
        result.push(entries.slice(i, i + 10));
    }

    return result;
});

const subCategoryPages = computed<HierarchyGridEntry[][]>(() => {
    const primary = activePrimaryCategory.value;
    if (!primary) {
        return [[]];
    }

    const visibleSubs = (primary.subCategories ?? []).filter(sub => !sub.hidden);
    const entries: HierarchyGridEntry[] = visibleSubs.map(category => ({
        kind: 'category',
        category
    }));
    entries.push({ kind: 'add' });

    const result: HierarchyGridEntry[][] = [];
    // Page 1 has "返回" in slot 1, so up to 9 entries on page 1
    result.push(entries.slice(0, 9));

    for (let i = 9; i < entries.length; i += 10) {
        result.push(entries.slice(i, i + 10));
    }

    return result;
});

const suggestedPages = computed<SuggestedCategoryTileItem[][]>(() => {
    const all = props.suggestedItems;
    if (all.length === 0) {
        return [[]];
    }

    const result: SuggestedCategoryTileItem[][] = [];
    // Page 1 has fixed "搜尋" in slot 1, so up to 9 suggested items on page 1
    result.push(all.slice(0, 9));

    for (let i = 9; i < all.length && result.length < 3; i += 10) {
        result.push(all.slice(i, i + 10));
    }

    return result;
});

function resetScroll(): void {
    activePage.value = 0;
    nextTick(() => {
        if (scrollerRef.value) {
            scrollerRef.value.scrollLeft = 0;
        }
    });
}

function openSearch(): void {
    isSearchOpen.value = true;
    nextTick(() => {
        searchInputRef.value?.focus();
    });
}

function closeSearch(): void {
    isSearchOpen.value = false;
    searchKeyword.value = '';
    searchInputRef.value?.blur();
    emit('search-blur');
}

watch(() => props.categories, () => {
    if (activePrimaryId.value && !visiblePrimaryCategories.value.some(cat => cat.id === activePrimaryId.value)) {
        activePrimaryId.value = null;
        resetScroll();
    }
});

watch(() => props.mode, () => {
    activePrimaryId.value = null;
    if (props.mode !== 'suggested' && isSearchOpen.value) {
        closeSearch();
    }
    resetScroll();
});

function getCircleStyle(color: string): Record<string, string> {
    const clean = (color || '5b7699').replace(/^#/, '');
    return {
        backgroundColor: `#${clean}`
    };
}

function getBackCircleStyle(color: string): Record<string, string> {
    const clean = (color || '5b7699').replace(/^#/, '');
    return {
        backgroundColor: `#${clean}66`
    };
}

function onSelectPrimary(primary: TransactionCategory): void {
    activePrimaryId.value = primary.id;
    resetScroll();

    const visibleSubs = (primary.subCategories ?? []).filter(sub => !sub.hidden);
    if (visibleSubs.length === 1 && visibleSubs[0]) {
        emit('update:modelValue', visibleSubs[0].id);
    }
}

function onBackToPrimary(): void {
    activePrimaryId.value = null;
    resetScroll();
}

function onSelectSubCategory(categoryId: string): void {
    emit('update:modelValue', categoryId);
}

function onSelectSuggested(item: SuggestedCategoryTileItem): void {
    emit('select-suggested', item);
}

function onSelectSearchResult(item: SuggestedCategoryTileItem): void {
    emit('select-suggested', item);
    closeSearch();
}

function onAddSubCategory(primaryCategory: TransactionCategory): void {
    emit('add-subcategory', primaryCategory);
}

function onAddPrimaryCategory(): void {
    emit('add-primary-category');
}

function onScroll(): void {
    const el = scrollerRef.value;
    if (!el || el.clientWidth <= 0) {
        return;
    }

    activePage.value = Math.round(el.scrollLeft / el.clientWidth);
}
</script>

<style>
.moze-category-grid-wrapper {
    width: 100%;
    padding: 6px 0 4px;
}

.moze-category-search-bar {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 14px 8px;
    width: 100%;
    box-sizing: border-box;
}

.moze-category-search-box {
    flex: 1 1 0%;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 8px;
    height: 38px;
    padding: 0 12px;
    border-radius: 12px;
    background-color: var(--moze-surface-elevated, #e7edf5);
    border: 1px solid var(--moze-border, rgba(20, 32, 51, 0.12));
    box-sizing: border-box;
}

.moze-category-search-icon {
    font-size: 16px;
    color: var(--moze-text-muted, #7b8799);
    flex-shrink: 0;
}

.moze-category-search-input {
    flex: 1 1 0%;
    width: 100%;
    min-width: 0;
    height: 100%;
    border: none;
    outline: none;
    background: transparent;
    color: var(--moze-text, inherit);
    font-size: 16px;
    line-height: normal;
}

.moze-category-search-input::placeholder {
    color: var(--moze-text-muted, #7b8799);
}

.moze-category-search-clear {
    appearance: none;
    width: auto;
    border: none;
    background: transparent;
    color: var(--moze-text-muted, #7b8799);
    padding: 0;
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-category-search-clear .icon {
    font-size: 16px;
}

.moze-category-search-cancel {
    appearance: none;
    width: auto;
    border: none;
    background: transparent;
    color: #4aa3df;
    font-size: 15px;
    font-weight: 500;
    padding: 4px 2px;
    white-space: nowrap;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-category-search-results {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    row-gap: 10px;
    column-gap: 4px;
    padding: 4px 10px 8px;
    max-height: 210px;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
    box-sizing: border-box;
}

.moze-category-search-empty {
    text-align: center;
    padding: 24px 16px;
    font-size: 13.5px;
    color: var(--moze-text-muted, #7b8799);
}

.moze-category-grid-scroller {
    display: flex;
    overflow-x: auto;
    scroll-snap-type: x mandatory;
    -webkit-overflow-scrolling: touch;
    scrollbar-width: none;
}

.moze-category-grid-scroller::-webkit-scrollbar {
    display: none;
}

.moze-category-grid-page {
    flex: 0 0 100%;
    width: 100%;
    scroll-snap-align: start;
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    row-gap: 12px;
    column-gap: 4px;
    padding: 4px 10px 6px;
    box-sizing: border-box;
}

.moze-category-tile {
    appearance: none;
    border: none;
    background: transparent;
    padding: 2px 0;
    margin: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-start;
    gap: 5px;
    cursor: pointer;
    min-width: 0;
    -webkit-tap-highlight-color: transparent;
}

.moze-category-circle {
    position: relative;
    width: 50px;
    height: 50px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: transform 0.14s ease, box-shadow 0.14s ease;
    box-shadow: 0 2px 6px rgba(0, 0, 0, 0.14);
}

.moze-category-tile:active .moze-category-circle {
    transform: scale(0.92);
}

.moze-category-tile.selected .moze-category-circle {
    box-shadow: 0 0 0 3px rgba(var(--f7-theme-color-rgb), 0.35), 0 2px 8px rgba(0, 0, 0, 0.2);
    transform: scale(1.04);
}

.dark .moze-category-tile.selected .moze-category-circle {
    box-shadow: 0 0 0 3.5px rgba(255, 255, 255, 0.38), 0 2px 10px rgba(0, 0, 0, 0.4);
}

.moze-category-glyph {
    --ebk-icon-font-size: 24px;
    font-size: 24px;
    color: #ffffff !important;
}

.moze-category-back-circle {
    box-shadow: none;
}

.moze-category-back-glyph {
    opacity: 0.65;
}

.moze-category-back-badge {
    position: absolute;
    right: -2px;
    bottom: -2px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background-color: rgba(24, 33, 47, 0.85);
    color: #ffffff;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 1.5px solid rgba(255, 255, 255, 0.25);
}

.moze-category-back-badge .icon {
    font-size: 10px;
}

.moze-category-add-circle,
.moze-category-search-circle {
    background-color: rgba(120, 140, 170, 0.22);
    box-shadow: none;
}

.dark .moze-category-add-circle,
.dark .moze-category-search-circle {
    background-color: #27374d;
}

.moze-category-add-icon {
    font-size: 23px;
    color: rgba(40, 56, 80, 0.72);
}

.dark .moze-category-add-icon {
    color: rgba(220, 232, 248, 0.82);
}

.moze-category-label {
    width: 100%;
    font-size: 11.5px;
    line-height: 1.25;
    text-align: center;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: rgba(0, 0, 0, 0.65);
    padding: 0 2px;
    box-sizing: border-box;
}

.dark .moze-category-label {
    color: rgba(210, 222, 240, 0.72);
}

.moze-category-sublabel {
    width: 100%;
    font-size: 10px;
    line-height: 1.1;
    text-align: center;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--moze-text-muted, #7b8799);
    margin-top: -3px;
    padding: 0 2px;
    box-sizing: border-box;
}

.moze-category-tile.selected .moze-category-label {
    color: var(--f7-text-color);
    font-weight: 600;
}

.dark .moze-category-tile.selected .moze-category-label {
    color: #ffffff;
}

.moze-category-dots {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 5px;
    padding-top: 2px;
}

.moze-category-dot {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background-color: rgba(120, 136, 160, 0.35);
    transition: width 0.15s ease, background-color 0.15s ease;
}

.moze-category-dot.active {
    width: 12px;
    border-radius: 999px;
    background-color: var(--f7-theme-color);
}

.dark .moze-category-dot.active {
    background-color: rgba(255, 255, 255, 0.85);
}
</style>
