<template>
    <f7-popup :opened="show" @popup:closed="onClosed">
        <f7-page>
            <f7-navbar :title="tt(favoriteIds ? 'Favorite Transaction Templates' : 'Transaction Templates')">
                <f7-nav-right>
                    <f7-link @click="$emit('update:show', false)">{{ tt('Done') }}</f7-link>
                </f7-nav-right>
            </f7-navbar>

            <f7-list strong inset dividers v-if="!groups.length && !favoriteIds">
                <f7-list-item :title="tt('No available template')"></f7-list-item>
                <f7-list-item link="#"
                              :title="tt('Add Transaction Template')"
                              @click.prevent="closeWithAction('add')">
                </f7-list-item>
            </f7-list>

            <f7-list strong inset dividers v-for="group in groups" :key="group.id">
                <f7-list-item group-title :title="group.name"></f7-list-item>
                <template v-for="{ template, categoryName } in group.items" :key="template.id">
                    <f7-list-item v-if="favoriteIds"
                                  checkbox
                                  :title="template.name"
                                  :subtitle="categoryName"
                                  :checked="favoriteIds.has(template.id)"
                                  @change="$emit('toggle-favorite', template.id)">
                    </f7-list-item>
                    <f7-list-item v-else
                                  link="#"
                                  :title="template.name"
                                  :subtitle="categoryName"
                                  @click.prevent="closeWithAction(template)">
                    </f7-list-item>
                </template>
            </f7-list>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { computed, shallowRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';
import type { TransactionTemplate } from '@/models/transaction_template.ts';

const props = defineProps<{
    show: boolean;
    favoriteIds?: ReadonlySet<string>;
}>();

const emit = defineEmits<{
    'update:show': [show: boolean];
    'select': [template: TransactionTemplate];
    'add': [];
    'toggle-favorite': [templateId: string];
}>();

const { tt } = useI18n();
const categoriesStore = useTransactionCategoriesStore();
const templatesStore = useTransactionTemplatesStore();
const pendingAction = shallowRef<TransactionTemplate | 'add' | null>(null);

const groups = computed(() => {
    const categories = categoriesStore.allTransactionCategoriesMap;
    const byCategory = new Map<string, {
        id: string;
        name: string;
        items: { template: TransactionTemplate; categoryName?: string }[];
    }>();

    for (const template of templatesStore.allVisibleNormalTemplates) {
        const category = categories[template.categoryId];
        const primary = category && (categories[category.parentId] || category);
        const id = primary?.id ?? '';
        let group = byCategory.get(id);

        if (!group) {
            group = { id, name: primary?.name ?? tt('No Category'), items: [] };
            byCategory.set(id, group);
        }

        group.items.push({ template, categoryName: category?.id === primary?.id ? undefined : category?.name });
    }

    return [...byCategory.values()];
});

function closeWithAction(action: TransactionTemplate | 'add'): void {
    if (!props.show || pendingAction.value) {
        return;
    }

    pendingAction.value = action;
    emit('update:show', false);
}

function onClosed(): void {
    const action = pendingAction.value;
    pendingAction.value = null;
    emit('update:show', false);

    if (action === 'add') {
        emit('add');
    } else if (action) {
        emit('select', action);
    }
}
</script>
