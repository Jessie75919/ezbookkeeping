import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

import { values } from '@/core/base.ts';
import { NormalizedText } from '@/core/text.ts';
import { DEFAULT_TAG_GROUP_ID } from '@/consts/tag.ts';

import { TransactionTag } from '@/models/transaction_tag.ts';

export type TransactionTagWithGroupHeader = TransactionTag | {
    type: 'subheader';
    title: string;
} | {
    type: 'addbutton';
}

export interface CommonTransactionTagSelectionProps {
    modelValue: string[];
    allowAddNewTag?: boolean;
    excludeGroupIds?: string[];
    recommendedTagIds?: readonly string[];
}

export function useTransactionTagSelectionBase(props: CommonTransactionTagSelectionProps, supportAddButtonInList: boolean, useClonedModelValue?: boolean) {
    const { tt } = useI18n();

    const transactionTagsStore = useTransactionTagsStore();

    const clonedModelValue = ref<string[]>(useClonedModelValue ? Array.from(props.modelValue) : []);
    const tagSearchContent = ref<string>('');

    const selectedTagIds = computed<Record<string, boolean>>(() => {
        const ret: Record<string, boolean> = {};

        if (useClonedModelValue) {
            for (const tagId of clonedModelValue.value) {
                ret[tagId] = true;
            }
        } else {
            for (const tagId of props.modelValue) {
                ret[tagId] = true;
            }
        }

        return ret;
    });

    const normalizedTagSearchContent = computed<string>(() => NormalizedText.normalizeForSearch(tagSearchContent.value));

    const allTagsWithGroupHeader = computed<TransactionTagWithGroupHeader[]>(() => getTagsWithGroupHeader(false, tag => {
        if (!tag.hidden) {
            return true;
        }

        if (selectedTagIds.value[tag.id]) {
            return true;
        }

        if (normalizedTagSearchContent.value && NormalizedText.normalizeForSearch(tag.name).indexOf(normalizedTagSearchContent.value) >= 0 && isAllFilteredTagHidden.value) {
            return true;
        }

        return false;
    }));

    const filteredTagsWithGroupHeader = computed<TransactionTagWithGroupHeader[]>(() => getTagsWithGroupHeader(false, filterTag, true));
    const filteredTagsWithGroupHeaderAndSelectedTagsOnTop = computed<TransactionTagWithGroupHeader[]>(() => getTagsWithGroupHeader(true, filterTag, true));

    const isAllFilteredTagHidden = computed<boolean>(() => {
        const lowerCaseTagSearchContent = NormalizedText.normalizeForSearch(tagSearchContent.value);
        let hiddenCount = 0;

        for (const tag of values(transactionTagsStore.allTransactionTagsMap)) {
            if (!lowerCaseTagSearchContent || NormalizedText.normalizeForSearch(tag.name).indexOf(lowerCaseTagSearchContent) >= 0) {
                if (!tag.hidden) {
                    return false;
                }

                hiddenCount++;
            }
        }

        return hiddenCount > 0;
    });

    function filterTag(tag: TransactionTag): boolean {
        if (normalizedTagSearchContent.value) {
            if (NormalizedText.normalizeForSearch(tag.name).indexOf(normalizedTagSearchContent.value) >= 0 && (!tag.hidden || isAllFilteredTagHidden.value)) {
                return true;
            } else {
                return false;
            }
        }

        return !tag.hidden || !!selectedTagIds.value[tag.id];
    }

    function getTagsWithGroupHeader(showSelectedTagsOnTop: boolean, tagFilterFn: (tag: TransactionTag) => boolean, includeRecommendations = false): TransactionTagWithGroupHeader[] {
        const result: TransactionTagWithGroupHeader[] = [];
        const selectedTags: TransactionTag[] = [];
        const recommendedTags = new Map<string, TransactionTag>();
        const tagsInDefaultGroup = transactionTagsStore.allTransactionTagsByGroupMap[DEFAULT_TAG_GROUP_ID];
        let addButtonAdded = false;

        if (includeRecommendations && !normalizedTagSearchContent.value) {
            for (const tagId of props.recommendedTagIds ?? []) {
                const tag = transactionTagsStore.allTransactionTagsMap[tagId];

                if (tag && !tag.hidden && !props.excludeGroupIds?.includes(tag.groupId) && !(showSelectedTagsOnTop && selectedTagIds.value[tagId])) {
                    recommendedTags.set(tagId, tag);
                }
            }
        }

        if (tagsInDefaultGroup && tagsInDefaultGroup.length > 0) {
            const visibleTags: TransactionTag[] = [];

            for (const tag of tagsInDefaultGroup) {
                if (recommendedTags.has(tag.id) || !tagFilterFn(tag)) {
                    continue;
                }

                if (showSelectedTagsOnTop && selectedTagIds.value[tag.id]) {
                    selectedTags.push(tag);
                } else {
                    visibleTags.push(tag);
                }
            }

            if (visibleTags.length > 0) {
                result.push({
                    type: 'subheader',
                    title: tt('Default Group')
                });

                result.push(...visibleTags);

                if (supportAddButtonInList && props.allowAddNewTag && !addButtonAdded) {
                    result.push({
                        type: 'addbutton'
                    });
                    addButtonAdded = true;
                }
            }
        }

        for (const tagGroup of transactionTagsStore.allTransactionTagGroups) {
            if (props.excludeGroupIds && props.excludeGroupIds.includes(tagGroup.id)) {
                continue;
            }

            const tags = transactionTagsStore.allTransactionTagsByGroupMap[tagGroup.id];

            if (!tags || tags.length < 1) {
                continue;
            }

            const visibleTags: TransactionTag[] = [];

            for (const tag of tags) {
                if (recommendedTags.has(tag.id) || !tagFilterFn(tag)) {
                    continue;
                }

                if (showSelectedTagsOnTop && selectedTagIds.value[tag.id]) {
                    selectedTags.push(tag);
                } else {
                    visibleTags.push(tag);
                }
            }

            if (visibleTags.length > 0) {
                result.push({
                    type: 'subheader',
                    title: tagGroup.name
                });

                result.push(...visibleTags);
            }
        }

        if (supportAddButtonInList && props.allowAddNewTag && !addButtonAdded) {
            result.push({
                type: 'addbutton'
            });
        }

        if (recommendedTags.size) {
            result.unshift({
                type: 'subheader',
                title: tt('Suggested for this category')
            }, ...recommendedTags.values());
        }

        if (showSelectedTagsOnTop && selectedTags.length > 0) {
            return [
                {
                    type: 'subheader',
                    title: tt('Selected Tags')
                },
                ...selectedTags,
                ...result
            ]
        } else {
            return result;
        }
    }

    return {
        // states
        clonedModelValue,
        tagSearchContent,
        // computed states
        selectedTagIds,
        allTagsWithGroupHeader,
        filteredTagsWithGroupHeader,
        filteredTagsWithGroupHeaderAndSelectedTagsOnTop
    };
}
